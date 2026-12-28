package api

import (
	"context"
	"log"
	"net/http"
	"regexp"

	"github.com/ssuleimenovv/flowscore/services/internal/auth"
	"github.com/ssuleimenovv/flowscore/services/internal/db"
)

// FollowStore keeps what the users follow: db.Follows.
type FollowStore interface {
	Add(ctx context.Context, userID string, t db.Follow) error
	Remove(ctx context.Context, userID string, t db.Follow) error
	List(ctx context.Context, userID string) ([]db.Follow, error)
}

// RegisterFollows adds the routes of api/openapi.yaml for the teams and
// players the signed-in user follows. PUT and DELETE say how it should end
// up, so sending one twice does no harm.
func RegisterFollows(mux *http.ServeMux, tokens auth.Tokens, store FollowStore) {
	mux.HandleFunc("GET /api/v1/me/follows", signedIn(tokens, followList(store)))
	for path, kind := range map[string]string{"teams": db.FollowTeam, "players": db.FollowPlayer} {
		mux.HandleFunc("PUT /api/v1/me/follows/"+path+"/{id}", signedIn(tokens, followChange(kind, store.Add)))
		mux.HandleFunc("DELETE /api/v1/me/follows/"+path+"/{id}", signedIn(tokens, followChange(kind, store.Remove)))
	}
}

// follows is the IDs only: enough for every "Подписаться" button to know its
// state from one request
type follows struct {
	Teams   []string `json:"teams"`
	Players []string `json:"players"`
}

func followList(store FollowStore) func(http.ResponseWriter, *http.Request, string) {
	return func(w http.ResponseWriter, r *http.Request, userID string) {
		list, err := store.List(r.Context(), userID)
		if err != nil {
			followError(w, err)
			return
		}
		out := follows{Teams: []string{}, Players: []string{}}
		for _, f := range list {
			if f.Kind == db.FollowTeam {
				out.Teams = append(out.Teams, f.ID)
			} else {
				out.Players = append(out.Players, f.ID)
			}
		}
		writeJSON(w, http.StatusOK, out)
	}
}

// ESPN's IDs are numbers: anything else is not worth a row
var espnID = regexp.MustCompile(`^[0-9]{1,10}$`)

// followChange is following or no longer following: the same but for what
// the store is told
func followChange(kind string, change func(context.Context, string, db.Follow) error) func(http.ResponseWriter, *http.Request, string) {
	return func(w http.ResponseWriter, r *http.Request, userID string) {
		id := r.PathValue("id")
		if !espnID.MatchString(id) {
			writeProblem(w, http.StatusUnprocessableEntity, "Not an ESPN ID")
			return
		}
		if err := change(r.Context(), userID, db.Follow{Kind: kind, ID: id}); err != nil {
			followError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func followError(w http.ResponseWriter, err error) {
	log.Printf("follows: %v", err)
	writeProblem(w, http.StatusInternalServerError, "Something went wrong")
}
