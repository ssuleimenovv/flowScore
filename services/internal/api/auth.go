package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/auth"
	"github.com/ssuleimenovv/flowscore/services/internal/db"
	"github.com/ssuleimenovv/flowscore/services/internal/mail"
)

// Accounts is what signing up and in need from the users table: db.Users
// does it, a test fakes it.
type Accounts interface {
	Create(ctx context.Context, email, name, hash string) (db.User, error)
	ByEmail(ctx context.Context, email string) (db.User, string, error)
	ByID(ctx context.Context, id string) (db.User, error)
	MarkVerified(ctx context.Context, id string) error
	SetPassword(ctx context.Context, id, hash string) error
	PasswordChangedAt(ctx context.Context, id string) (*time.Time, error)
	Rename(ctx context.Context, id, name string) error
}

// CodeStore keeps the codes sent by email: db.Codes.
type CodeStore interface {
	Put(ctx context.Context, userID, purpose, hash string, ttl, gap time.Duration) error
	Use(ctx context.Context, userID, purpose, hash string) (int, error)
}

// SessionStore keeps where the users are signed in: db.Sessions.
type SessionStore interface {
	Start(ctx context.Context, userID, hash string, ttl time.Duration) error
	Extend(ctx context.Context, hash string, ttl time.Duration) (string, error)
	End(ctx context.Context, hash string) error
	EndAll(ctx context.Context, userID string) error
	EndOthers(ctx context.Context, hash string) error
	Count(ctx context.Context, userID string) (int, error)
}

// Auth is signing up and in: the users, the email codes and the way they
// are sent, the access tokens and the sessions that renew them.
type Auth struct {
	Users    Accounts
	Codes    CodeStore
	Hasher   auth.Codes
	Mail     mail.Sender
	Tokens   auth.Tokens
	Sessions SessionStore
}

// A code counts for 10 minutes; a new one goes out at most once a minute
const (
	codeTTL = 10 * time.Minute
	codeGap = time.Minute
)

// A device stays signed in for 60 days after its last visit
const sessionTTL = 60 * 24 * time.Hour

// Register adds the auth routes of api/openapi.yaml.
func (a Auth) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/register", a.register)
	mux.HandleFunc("POST /api/v1/auth/login", a.login)
	mux.HandleFunc("POST /api/v1/auth/verify", a.verify)
	mux.HandleFunc("POST /api/v1/auth/resend", a.resend)
	mux.HandleFunc("POST /api/v1/auth/forgot", a.forgot)
	mux.HandleFunc("POST /api/v1/auth/reset", a.reset)
	mux.HandleFunc("POST /api/v1/auth/refresh", a.refresh)
	mux.HandleFunc("POST /api/v1/auth/logout", a.logout)
	mux.HandleFunc("GET /api/v1/me", signedIn(a.Tokens, a.me))
	a.registerAccount(mux)
}

type user struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

// session is what a confirmed sign-in gets: the token to send from now on,
// the one to renew it with, and who it is
type session struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refreshToken"`
	User         user   `json:"user"`
}

// pending is the answer while a code is on its way: the email it went to
type pending struct {
	Email string `json:"email"`
}

type credentials struct {
	Name     string `json:"name"` // signing up only
	Email    string `json:"email"`
	Password string `json:"password"`
	Code     string `json:"code"` // confirming only
}

func (a Auth) register(w http.ResponseWriter, r *http.Request) {
	in, ok := readCredentials(w, r)
	if !ok {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || !strings.Contains(in.Email, "@") {
		writeProblem(w, http.StatusUnprocessableEntity, "Name and email are required")
		return
	}
	if err := auth.CheckPassword(in.Password); err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, "Weak password")
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		serverError(w, "hash", err)
		return
	}
	u, err := a.Users.Create(r.Context(), in.Email, name, hash)
	if errors.Is(err, db.ErrEmailTaken) {
		writeProblem(w, http.StatusConflict, "Email already registered")
		return
	}
	if err != nil {
		serverError(w, "sign up", err)
		return
	}
	// No token yet: the account waits for the code from the email
	if err := a.sendCode(r.Context(), u, db.Verify); err != nil {
		mailError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, pending{Email: u.Email})
}

// dummyHash is checked against when no one has the email, so an unknown
// email takes as long to answer as a wrong password: the timing does not
// tell which emails are signed up
var dummyHash, _ = auth.HashPassword("not anyone's password 0")

func (a Auth) login(w http.ResponseWriter, r *http.Request) {
	in, ok := readCredentials(w, r)
	if !ok {
		return
	}
	u, hash, err := a.Users.ByEmail(r.Context(), in.Email)
	if errors.Is(err, db.ErrNoUser) {
		auth.SamePassword(dummyHash, in.Password)
	} else if err != nil {
		serverError(w, "sign in", err)
		return
	}
	// One answer for both, so it does not tell which one was wrong
	if err != nil || !auth.SamePassword(hash, in.Password) {
		writeProblem(w, http.StatusUnauthorized, "Wrong email or password")
		return
	}
	// The right password but an email not confirmed yet: a new code, unless
	// one went out a moment ago, and the client opens the code screen
	if !u.Verified {
		if err := a.sendCode(r.Context(), u, db.Verify); err != nil && !errors.Is(err, db.ErrTooSoon) {
			mailError(w, err)
			return
		}
		writeProblem(w, http.StatusForbidden, "Email not verified")
		return
	}
	a.startSession(w, r, u)
}

// verify checks the code from the email. The right one confirms the email
// and signs in
func (a Auth) verify(w http.ResponseWriter, r *http.Request) {
	in, ok := readCredentials(w, r)
	if !ok {
		return
	}
	u, _, err := a.Users.ByEmail(r.Context(), in.Email)
	// An unknown email gets what a lost code gets
	if errors.Is(err, db.ErrNoUser) {
		writeProblem(w, http.StatusGone, "No code to check")
		return
	}
	if err != nil {
		serverError(w, "verify", err)
		return
	}
	if !a.useCode(r.Context(), w, u, db.Verify, in.Code) {
		return
	}
	if err := a.Users.MarkVerified(r.Context(), u.ID); err != nil {

		serverError(w, "verify", err)
		return
	}
	a.startSession(w, r, u)
}

// resend sends a new code. It answers an unknown or confirmed email the same,
// so it does not tell which emails are signed up
func (a Auth) resend(w http.ResponseWriter, r *http.Request) {
	in, ok := readCredentials(w, r)
	if !ok {
		return
	}
	u, _, err := a.Users.ByEmail(r.Context(), in.Email)
	if err != nil && !errors.Is(err, db.ErrNoUser) {
		serverError(w, "resend", err)
		return
	}
	if err == nil && !u.Verified {
		err := a.sendCode(r.Context(), u, db.Verify)
		if errors.Is(err, db.ErrTooSoon) {
			w.Header().Set("Retry-After", "60")
			writeProblem(w, http.StatusTooManyRequests, "Wait a minute before another code")
			return
		}
		if err != nil {
			mailError(w, err)
			return
		}
	}
	writeJSON(w, http.StatusAccepted, pending{Email: in.Email})
}

// forgot sends a code to set a new password with. Every email gets the same
// answer, known or not; a code asked for again within the minute is not sent,
// and the screen counts that minute down itself
func (a Auth) forgot(w http.ResponseWriter, r *http.Request) {
	in, ok := readCredentials(w, r)
	if !ok {
		return
	}
	u, _, err := a.Users.ByEmail(r.Context(), in.Email)
	if err != nil && !errors.Is(err, db.ErrNoUser) {
		serverError(w, "forgot", err)
		return
	}
	if err == nil {
		if err := a.sendCode(r.Context(), u, db.Reset); err != nil && !errors.Is(err, db.ErrTooSoon) {
			mailError(w, err)
			return
		}
	}
	writeJSON(w, http.StatusAccepted, pending{Email: in.Email})
}

// reset sets a new password with the code from the email. The code shows the
// email is the user's, so it confirms it too, and signs in. A weak password
// is turned away before the code is checked, so it costs no try
func (a Auth) reset(w http.ResponseWriter, r *http.Request) {
	in, ok := readCredentials(w, r)
	if !ok {
		return
	}
	if err := auth.CheckPassword(in.Password); err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, "Weak password")
		return
	}
	u, _, err := a.Users.ByEmail(r.Context(), in.Email)
	if errors.Is(err, db.ErrNoUser) {
		writeProblem(w, http.StatusGone, "No code to check")
		return
	}
	if err != nil {
		serverError(w, "reset", err)
		return
	}
	if !a.useCode(r.Context(), w, u, db.Reset, in.Code) {
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		serverError(w, "hash", err)
		return
	}
	if err := a.Users.SetPassword(r.Context(), u.ID, hash); err != nil {
		serverError(w, "reset", err)
		return
	}
	// Whoever knew the old password is signed out everywhere
	if err := a.Sessions.EndAll(r.Context(), u.ID); err != nil {
		serverError(w, "reset", err)
		return
	}
	a.startSession(w, r, u)
}

// refresh trades a refresh token for a new access token and counts the
// session's 60 days anew. The refresh token stays the same, so two tabs
// renewing at once do not sign each other out
func (a Auth) refresh(w http.ResponseWriter, r *http.Request) {
	token, ok := readRefresh(w, r)
	if !ok {
		return
	}
	id, err := a.Sessions.Extend(r.Context(), auth.HashRefresh(token), sessionTTL)
	if errors.Is(err, db.ErrNoSession) {
		writeProblem(w, http.StatusUnauthorized, "Session expired")
		return
	}
	if err != nil {
		serverError(w, "refresh", err)
		return
	}
	u, err := a.Users.ByID(r.Context(), id)
	// The account was deleted a moment ago
	if errors.Is(err, db.ErrNoUser) {
		writeProblem(w, http.StatusUnauthorized, "Session expired")
		return
	}
	if err != nil {
		serverError(w, "refresh", err)
		return
	}
	a.writeSession(w, u, token)
}

// logout ends the session of one device. It needs no access token, which may
// have expired by then, and a session already gone is fine too
func (a Auth) logout(w http.ResponseWriter, r *http.Request) {
	token, ok := readRefresh(w, r)
	if !ok {
		return
	}
	if err := a.Sessions.End(r.Context(), auth.HashRefresh(token)); err != nil {
		serverError(w, "sign out", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a Auth) me(w http.ResponseWriter, r *http.Request, userID string) {
	u, err := a.Users.ByID(r.Context(), userID)
	// A token outlives an account deleted after it was issued
	if errors.Is(err, db.ErrNoUser) {
		writeProblem(w, http.StatusUnauthorized, "Sign in first")
		return
	}
	if err != nil {
		serverError(w, "me", err)
		return
	}
	writeJSON(w, http.StatusOK, user{ID: u.ID, Email: u.Email, Name: u.Name})
}

// sendCode makes a code, keeps its hash and emails the code itself.
// db.ErrTooSoon means one went out less than a minute ago
func (a Auth) sendCode(ctx context.Context, u db.User, purpose string) error {
	code, err := auth.NewCode()
	if err != nil {
		return err
	}
	if err := a.Codes.Put(ctx, u.ID, purpose, a.Hasher.Hash(u.ID, purpose, code), codeTTL, codeGap); err != nil {
		return err
	}
	return a.Mail.Send(ctx, mail.CodeMail(u.Email, code, purpose == db.Reset))
}

// useCode checks a code from the email and answers a wrong or lost one
// itself; true means it was right, and it is used up
func (a Auth) useCode(ctx context.Context, w http.ResponseWriter, u db.User, purpose, code string) bool {
	code = strings.TrimSpace(code)
	left, err := a.Codes.Use(ctx, u.ID, purpose, a.Hasher.Hash(u.ID, purpose, code))
	switch {
	case errors.Is(err, db.ErrWrongCode):
		writeWrongCode(w, left)
		return false
	case errors.Is(err, db.ErrNoCode):
		writeProblem(w, http.StatusGone, "No code to check")
		return false
	case err != nil:
		serverError(w, "check code", err)
		return false
	}
	return true
}

// startSession signs a device in: a new refresh token, kept as its hash
func (a Auth) startSession(w http.ResponseWriter, r *http.Request, u db.User) {
	refresh, err := auth.NewRefresh()
	if err != nil {
		serverError(w, "session", err)
		return
	}
	if err := a.Sessions.Start(r.Context(), u.ID, auth.HashRefresh(refresh), sessionTTL); err != nil {
		serverError(w, "session", err)
		return
	}
	a.writeSession(w, u, refresh)
}

func (a Auth) writeSession(w http.ResponseWriter, u db.User, refresh string) {
	token, err := a.Tokens.Issue(u.ID, time.Now())
	if err != nil {
		serverError(w, "token", err)
		return
	}
	writeJSON(w, http.StatusOK, session{
		Token:        token,
		RefreshToken: refresh,
		User:         user{ID: u.ID, Email: u.Email, Name: u.Name},
	})
}

func readRefresh(w http.ResponseWriter, r *http.Request) (string, bool) {
	var in struct {
		RefreshToken string `json:"refreshToken"`
	}
	body := http.MaxBytesReader(w, r.Body, 4<<10)
	if err := json.NewDecoder(body).Decode(&in); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid request")
		return "", false
	}
	return in.RefreshToken, true
}

func readCredentials(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	var in credentials
	body := http.MaxBytesReader(w, r.Body, 4<<10)
	if err := json.NewDecoder(body).Decode(&in); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid request")
		return credentials{}, false
	}
	in.Email = auth.NormalizeEmail(in.Email)
	return in, true
}

// wrongCode is the problem a wrong code gets: how many tries are left
type wrongCode struct {
	problem
	AttemptsLeft int `json:"attemptsLeft"`
}

func writeWrongCode(w http.ResponseWriter, left int) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(http.StatusUnprocessableEntity)
	p := wrongCode{problem{Type: "about:blank", Title: "Wrong code", Status: http.StatusUnprocessableEntity}, left}
	if err := json.NewEncoder(w).Encode(p); err != nil {
		log.Printf("write problem: %v", err)
	}
}

// serverError logs what went wrong and tells the client only that it did
func serverError(w http.ResponseWriter, what string, err error) {
	log.Printf("auth: %s: %v", what, err)
	writeProblem(w, http.StatusInternalServerError, "Something went wrong")
}

// mailError: the code could not be sent; the user can ask for it again
func mailError(w http.ResponseWriter, err error) {
	log.Printf("auth: send code: %v", err)
	writeProblem(w, http.StatusBadGateway, "Could not send the email")
}

// signedIn lets through a request with a valid access token, telling next
// whose it is; any other request gets 401, and the client signs in again.
func signedIn(tokens auth.Tokens, next func(w http.ResponseWriter, r *http.Request, userID string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			writeProblem(w, http.StatusUnauthorized, "Sign in first")
			return
		}
		id, err := tokens.UserID(token)
		if err != nil {
			writeProblem(w, http.StatusUnauthorized, "Session expired")
			return
		}
		next(w, r, id)
	}
}
