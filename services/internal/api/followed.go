package api

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/auth"
	"github.com/ssuleimenovv/flowscore/services/internal/live"
)

// How far back the notifications go
const followedFor = 14 * 24 * time.Hour

// FollowedMatches has the finished matches of the teams a user follows:
// db.Matches.
type FollowedMatches interface {
	Followed(ctx context.Context, userID string, since time.Time) ([]live.Snapshot, error)
}

// followedMatch is a card of the home screen and the events of the match:
// all the notifications are made from
type followedMatch struct {
	matchSummary
	Events []live.MatchEvent `json:"events"` // oldest first
}

// RegisterFollowedMatches adds the past of the notifications. The matches
// under way are in GET /matches.
func RegisterFollowedMatches(mux *http.ServeMux, tokens auth.Tokens, matches FollowedMatches) {
	mux.HandleFunc("GET /api/v1/me/matches", signedIn(tokens, func(w http.ResponseWriter, r *http.Request, userID string) {
		snaps, err := matches.Followed(r.Context(), userID, time.Now().Add(-followedFor))
		if err != nil {
			log.Printf("followed matches: %v", err)
			writeProblem(w, http.StatusInternalServerError, "Something went wrong")
			return
		}
		items := make([]followedMatch, 0, len(snaps))
		for _, s := range snaps {
			items = append(items, followedMatch{matchSummary: toSummary(s), Events: orEmpty(s.Events)})
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	}))
}
