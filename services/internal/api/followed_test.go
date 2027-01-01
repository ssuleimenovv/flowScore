package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/auth"
	"github.com/ssuleimenovv/flowscore/services/internal/event"
	"github.com/ssuleimenovv/flowscore/services/internal/live"
)

// followed is a fake db.Matches: the finished matches of each user's teams
type followed map[string][]live.Snapshot

func (f followed) Followed(_ context.Context, userID string, since time.Time) ([]live.Snapshot, error) {
	if userID == "broken" {
		return nil, errors.New("no database")
	}
	if ago := time.Since(since); ago < 13*24*time.Hour || ago > 15*24*time.Hour {
		return nil, errors.New("not two weeks")
	}
	return f[userID], nil
}

func TestFollowedMatches(t *testing.T) {
	tokens := auth.Tokens{Secret: []byte("a secret of at least thirty-two bytes"), TTL: 15 * time.Minute}
	mux := http.NewServeMux()
	RegisterFollowedMatches(mux, tokens, followed{"ayan": {{
		Match:  event.Match{ID: "1", Source: "espn", Home: event.Team{ID: "382"}},
		Status: "finished",
		Score:  live.Score{Home: 2},
		Events: []live.MatchEvent{{ID: "goal", Minute: 30}},
	}}})

	get := func(user string, want int) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/me/matches", nil)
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
			t.Errorf("as %q: %d, want %d", user, rec.Code, want)
		}
		return rec.Body.String()
	}

	var got struct{ Items []followedMatch }
	if err := json.Unmarshal([]byte(get("ayan", http.StatusOK)), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 1 || got.Items[0].ID != "1" || got.Items[0].Score.Home != 2 ||
		len(got.Items[0].Events) != 1 || got.Items[0].Points == nil {
		t.Errorf("got %+v", got.Items)
	}
	if body := get("other", http.StatusOK); body != "{\"items\":[]}\n" {
		t.Errorf("no matches: %q, want an empty list", body)
	}
	get("", http.StatusUnauthorized)
	get("broken", http.StatusInternalServerError)
}
