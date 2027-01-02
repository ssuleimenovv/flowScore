package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ssuleimenovv/flowscore/services/internal/auth"
	"github.com/ssuleimenovv/flowscore/services/internal/db"
)

// A longer name fits nowhere on the screens
const maxName = 60

// registerAccount adds what the signed-in user changes on the settings page.
func (a Auth) registerAccount(mux *http.ServeMux) {
	mux.HandleFunc("PUT /api/v1/me", signedIn(a.Tokens, a.rename))
	mux.HandleFunc("GET /api/v1/me/security", signedIn(a.Tokens, a.security))
	mux.HandleFunc("POST /api/v1/me/password", signedIn(a.Tokens, a.changePassword))
	mux.HandleFunc("POST /api/v1/auth/logout-others", a.logoutOthers)
}

func (a Auth) rename(w http.ResponseWriter, r *http.Request, userID string) {
	var in struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > maxName {
		writeProblem(w, http.StatusUnprocessableEntity, "The name is empty or too long")
		return
	}
	if err := a.Users.Rename(r.Context(), userID, name); err != nil {
		serverError(w, "rename", err)
		return
	}
	a.me(w, r, userID)
}

type security struct {
	Sessions          int        `json:"sessions"`
	PasswordChangedAt *time.Time `json:"passwordChangedAt"` // null: never
}

func (a Auth) security(w http.ResponseWriter, r *http.Request, userID string) {
	n, err := a.Sessions.Count(r.Context(), userID)
	if err != nil {
		serverError(w, "security", err)
		return
	}
	changed, err := a.Users.PasswordChangedAt(r.Context(), userID)
	if err != nil {
		serverError(w, "security", err)
		return
	}
	writeJSON(w, http.StatusOK, security{Sessions: n, PasswordChangedAt: changed})
}

// changePassword asks for the password in use too: a phone left unlocked is
// not enough to take the account. Every other device is signed out, and this
// one gets a new session.
func (a Auth) changePassword(w http.ResponseWriter, r *http.Request, userID string) {
	var in struct {
		Password    string `json:"password"`
		NewPassword string `json:"newPassword"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if err := auth.CheckPassword(in.NewPassword); err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, "Weak password")
		return
	}
	u, err := a.Users.ByID(r.Context(), userID)
	if errors.Is(err, db.ErrNoUser) {
		writeProblem(w, http.StatusUnauthorized, "Sign in first")
		return
	}
	if err != nil {
		serverError(w, "change password", err)
		return
	}
	_, hash, err := a.Users.ByEmail(r.Context(), u.Email)
	if err != nil {
		serverError(w, "change password", err)
		return
	}
	// Not 401: that one means the access token, and the client would renew it
	if !auth.SamePassword(hash, in.Password) {
		writeProblem(w, http.StatusForbidden, "Wrong password")
		return
	}
	if hash, err = auth.HashPassword(in.NewPassword); err != nil {
		serverError(w, "hash", err)
		return
	}
	if err := a.Users.SetPassword(r.Context(), userID, hash); err != nil {
		serverError(w, "change password", err)
		return
	}
	if err := a.Sessions.EndAll(r.Context(), userID); err != nil {
		serverError(w, "change password", err)
		return
	}
	a.startSession(w, r, u)
}

// logoutOthers leaves only the device whose refresh token it is. The others
// may go on for up to 15 minutes, until their access tokens run out
func (a Auth) logoutOthers(w http.ResponseWriter, r *http.Request) {
	token, ok := readRefresh(w, r)
	if !ok {
		return
	}
	if err := a.Sessions.EndOthers(r.Context(), auth.HashRefresh(token)); err != nil {
		serverError(w, "sign out others", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func readJSON(w http.ResponseWriter, r *http.Request, in any) bool {
	body := http.MaxBytesReader(w, r.Body, 4<<10)
	if err := json.NewDecoder(body).Decode(in); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid request")
		return false
	}
	return true
}
