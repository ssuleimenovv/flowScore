package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/auth"
	"github.com/ssuleimenovv/flowscore/services/internal/db"
)

// fakeFollows is the follows table: each user's list, the latest first
type fakeFollows map[string][]db.Follow

func (f fakeFollows) Add(_ context.Context, userID string, t db.Follow) error {
	if !slices.Contains(f[userID], t) {
		f[userID] = append([]db.Follow{t}, f[userID]...)
	}
	return nil
}

func (f fakeFollows) Remove(_ context.Context, userID string, t db.Follow) error {
	f[userID] = slices.DeleteFunc(f[userID], func(x db.Follow) bool { return x == t })
	return nil
}

func (f fakeFollows) List(_ context.Context, userID string) ([]db.Follow, error) {
	return f[userID], nil
}

func TestFollows(t *testing.T) {
	tokens := auth.Tokens{Secret: []byte("a secret of at least thirty-two bytes"), TTL: 15 * time.Minute}
	mux := http.NewServeMux()
	RegisterFollows(mux, tokens, fakeFollows{})

	// do sends a request as the user, or as a guest when there is none
	do := func(user, method, path string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/me/follows"+path, nil)
		if user != "" {
			token, err := tokens.Issue(user, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("%s %q as %q: %d, want %d: %s", method, path, user, rec.Code, want, rec.Body)
		}
		return rec
	}
	list := func(user string, teams, players []string) {
		t.Helper()
		var got follows
		if err := json.Unmarshal(do(user, http.MethodGet, "", http.StatusOK).Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		// null would break the client: an empty list is []
		if got.Teams == nil || got.Players == nil || !slices.Equal(got.Teams, teams) || !slices.Equal(got.Players, players) {
			t.Errorf("%s follows %+v, want %v and %v", user, got, teams, players)
		}
	}

	list("ayan", nil, nil)
	do("ayan", http.MethodPut, "/teams/382", http.StatusNoContent)
	do("ayan", http.MethodPut, "/teams/382", http.StatusNoContent) // twice is fine
	do("ayan", http.MethodPut, "/teams/359", http.StatusNoContent)
	do("ayan", http.MethodPut, "/players/253989", http.StatusNoContent)
	list("ayan", []string{"359", "382"}, []string{"253989"})
	list("other", nil, nil)

	do("ayan", http.MethodDelete, "/teams/382", http.StatusNoContent)
	do("ayan", http.MethodDelete, "/teams/382", http.StatusNoContent)
	list("ayan", []string{"359"}, []string{"253989"})

	// A guest follows nothing, and only numbers are IDs
	do("", http.MethodGet, "", http.StatusUnauthorized)
	do("", http.MethodPut, "/teams/382", http.StatusUnauthorized)
	do("ayan", http.MethodPut, "/teams/arsenal", http.StatusUnprocessableEntity)
	do("ayan", http.MethodPut, "/players/12345678901", http.StatusUnprocessableEntity)
	do("ayan", http.MethodPut, "/leagues/1", http.StatusNotFound)
}
