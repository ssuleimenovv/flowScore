package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/ssuleimenovv/flowscore/services/internal/auth"
	"github.com/ssuleimenovv/flowscore/services/internal/db"
)

// PushStore keeps the browsers that get push notifications: db.Push.
type PushStore interface {
	Save(ctx context.Context, userID string, s db.PushSubscription) error
	Remove(ctx context.Context, userID, endpoint string) error
}

// RegisterPush adds the routes that turn push notifications on and off for
// the browser asking. key is the public one a browser subscribes with; ""
// when the server has none, and then it sends no notifications.
func RegisterPush(mux *http.ServeMux, tokens auth.Tokens, store PushStore, key string) {
	mux.HandleFunc("GET /api/v1/push/key", func(w http.ResponseWriter, _ *http.Request) {
		if key == "" {
			writeProblem(w, http.StatusNotFound, "Push notifications are not set up")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"key": key})
	})
	mux.HandleFunc("PUT /api/v1/me/push", signedIn(tokens, pushOn(store)))
	mux.HandleFunc("DELETE /api/v1/me/push", signedIn(tokens, pushOff(store)))
}

// pushSubscription is the browser's own PushSubscription as it turns into
// JSON, and the settings of the notifications page beside it
type pushSubscription struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
	Settings struct {
		Jumps     bool `json:"jumps"`
		Goals     bool `json:"goals"`
		Matches   bool `json:"matches"`
		Threshold int  `json:"threshold"`
	} `json:"settings"`
}

func pushOn(store PushStore) func(http.ResponseWriter, *http.Request, string) {
	return func(w http.ResponseWriter, r *http.Request, userID string) {
		var in pushSubscription
		body := http.MaxBytesReader(w, r.Body, 4<<10)
		if err := json.NewDecoder(body).Decode(&in); err != nil {
			writeProblem(w, http.StatusBadRequest, "Invalid request")
			return
		}
		t := in.Settings.Threshold
		if !pushEndpoint(in.Endpoint) || in.Keys.P256dh == "" || in.Keys.Auth == "" || t < 5 || t > 30 {
			writeProblem(w, http.StatusUnprocessableEntity, "Not a push subscription")
			return
		}
		err := store.Save(r.Context(), userID, db.PushSubscription{
			Endpoint: in.Endpoint, P256dh: in.Keys.P256dh, Auth: in.Keys.Auth,
			Jumps: in.Settings.Jumps, Goals: in.Settings.Goals, Matches: in.Settings.Matches, Threshold: t,
		})
		pushDone(w, err)
	}
}

func pushOff(store PushStore) func(http.ResponseWriter, *http.Request, string) {
	return func(w http.ResponseWriter, r *http.Request, userID string) {
		pushDone(w, store.Remove(r.Context(), userID, r.URL.Query().Get("endpoint")))
	}
}

func pushDone(w http.ResponseWriter, err error) {
	if err != nil {
		log.Printf("push: %v", err)
		writeProblem(w, http.StatusInternalServerError, "Something went wrong")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// The push services of Chrome, Firefox, Safari and Edge
var pushHosts = []string{"fcm.googleapis.com", "push.services.mozilla.com", "push.apple.com", "notify.windows.com"}

// pushEndpoint tells a real push service from any other address. The server
// will send requests there, so an address of the caller's choosing would let
// them reach what only the server can.
func pushEndpoint(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	for _, host := range pushHosts {
		if u.Host == host || strings.HasSuffix(u.Host, "."+host) {
			return true
		}
	}
	return false
}
