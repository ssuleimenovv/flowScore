package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/auth"
	"github.com/ssuleimenovv/flowscore/services/internal/db"
)

func (f fakeUsers) Rename(_ context.Context, id, name string) error {
	for _, row := range f {
		if row.user.ID == id {
			row.user.Name = name
		}
	}
	return nil
}

func (f fakeUsers) PasswordChangedAt(context.Context, string) (*time.Time, error) { return nil, nil }

func (f fakeSessions) Count(_ context.Context, userID string) (int, error) {
	n := 0
	for _, id := range f {
		if id == userID {
			n++
		}
	}
	return n, nil
}

func (f fakeSessions) EndOthers(_ context.Context, hash string) error {
	for other, id := range f {
		if id == f[hash] && other != hash {
			delete(f, other)
		}
	}
	return nil
}

// as sends a request of the signed-in user and reads the answer into out
func as(t *testing.T, token, method, url, body string, out any) int {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			t.Fatal(err)
		}
	}
	return res.StatusCode
}

func TestAccount(t *testing.T) {
	s := newAuthServer(t)
	hash, err := auth.HashPassword("flowscore1")
	if err != nil {
		t.Fatal(err)
	}
	s.users["ayan@mail.com"] = &fakeUser{db.User{ID: "u1", Email: "ayan@mail.com", Name: "Аян", Verified: true}, hash}
	signIn := func(password string) (sess session) {
		t.Helper()
		post(t, s.url+"/auth/login", `{"email":"ayan@mail.com","password":"`+password+`"}`, &sess)
		if sess.Token == "" {
			t.Fatalf("%s does not sign in", password)
		}
		return sess
	}
	laptop, phone := signIn("flowscore1"), signIn("flowscore1")
	devices := func() int {
		t.Helper()
		var got security
		if code := as(t, laptop.Token, "GET", s.url+"/me/security", "", &got); code != http.StatusOK {
			t.Fatalf("security: %d", code)
		}
		return got.Sessions
	}

	var u user
	if code := as(t, laptop.Token, "PUT", s.url+"/me", `{"name":" Аян Ж "}`, &u); code != http.StatusOK || u.Name != "Аян Ж" {
		t.Errorf("rename: %d %+v", code, u)
	}
	for _, name := range []string{" ", strings.Repeat("я", maxName+1)} {
		if code := as(t, laptop.Token, "PUT", s.url+"/me", `{"name":"`+name+`"}`, nil); code != http.StatusUnprocessableEntity {
			t.Errorf("name %q: %d, want 422", name, code)
		}
	}

	if n := devices(); n != 2 {
		t.Errorf("%d devices, want 2", n)
	}
	if code := as(t, "", "POST", s.url+"/auth/logout-others", `{"refreshToken":"`+laptop.RefreshToken+`"}`, nil); code != http.StatusNoContent {
		t.Errorf("sign out others: %d", code)
	}
	if code := as(t, "", "POST", s.url+"/auth/refresh", `{"refreshToken":"`+phone.RefreshToken+`"}`, nil); code != http.StatusUnauthorized {
		t.Errorf("the phone is still in: %d", code)
	}
	if n := devices(); n != 1 {
		t.Errorf("%d devices, want 1", n)
	}

	change := func(old, next string, out any) int {
		t.Helper()
		return as(t, laptop.Token, "POST", s.url+"/me/password", `{"password":"`+old+`","newPassword":"`+next+`"}`, out)
	}
	if code := change("not it 1", "flowscore2", nil); code != http.StatusForbidden {
		t.Errorf("wrong password: %d, want 403", code)
	}
	if code := change("flowscore1", "short", nil); code != http.StatusUnprocessableEntity {
		t.Errorf("weak password: %d, want 422", code)
	}
	var fresh session
	if code := change("flowscore1", "flowscore2", &fresh); code != http.StatusOK || fresh.RefreshToken == laptop.RefreshToken {
		t.Errorf("change: %d", code)
	}
	if n := devices(); n != 1 {
		t.Errorf("%d devices after the change, want 1", n)
	}
	signIn("flowscore2")
}
