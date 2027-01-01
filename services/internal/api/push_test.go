package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/auth"
	"github.com/ssuleimenovv/flowscore/services/internal/db"
)

// fakePush is the push_subscriptions table: the browsers by their endpoint
type fakePush map[string]db.PushSubscription

func (f fakePush) Save(_ context.Context, _ string, s db.PushSubscription) error {
	f[s.Endpoint] = s
	return nil
}

func (f fakePush) Remove(_ context.Context, _, endpoint string) error {
	delete(f, endpoint)
	return nil
}

func TestPush(t *testing.T) {
	tokens := auth.Tokens{Secret: []byte("a secret of at least thirty-two bytes"), TTL: 15 * time.Minute}
	store := fakePush{}
	mux := http.NewServeMux()
	RegisterPush(mux, tokens, store, "public-key")
	token, err := tokens.Issue("ayan", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	do := func(method, query, body string, want int) {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/me/push"+query, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("%s %s: %d, want %d: %s", method, body, rec.Code, want, rec.Body)
		}
	}
	on := func(endpoint, threshold string) string {
		return `{"endpoint":"` + endpoint + `","keys":{"p256dh":"p","auth":"a"},
			"settings":{"jumps":true,"goals":false,"matches":true,"threshold":` + threshold + `}}`
	}

	const chrome = "https://fcm.googleapis.com/fcm/send/abc"
	do(http.MethodPut, "", on(chrome, "20"), http.StatusNoContent)
	want := db.PushSubscription{Endpoint: chrome, P256dh: "p", Auth: "a", Jumps: true, Matches: true, Threshold: 20}
	if store[chrome] != want {
		t.Errorf("kept %+v, want %+v", store[chrome], want)
	}
	do(http.MethodDelete, "?endpoint="+url.QueryEscape(chrome), "", http.StatusNoContent)
	if len(store) != 0 {
		t.Errorf("still kept: %v", store)
	}

	do(http.MethodPut, "", "{", http.StatusBadRequest)
	do(http.MethodPut, "", on(chrome, "90"), http.StatusUnprocessableEntity)
	do(http.MethodPut, "", `{"endpoint":"`+chrome+`","settings":{"threshold":15}}`, http.StatusUnprocessableEntity)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/v1/me/push", strings.NewReader(on(chrome, "20"))))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("a guest: %d, want 401", rec.Code)
	}
}

func TestPushKey(t *testing.T) {
	for key, want := range map[string]int{"public-key": http.StatusOK, "": http.StatusNotFound} {
		mux := http.NewServeMux()
		RegisterPush(mux, auth.Tokens{}, fakePush{}, key)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/push/key", nil))
		if rec.Code != want || !strings.Contains(rec.Body.String(), key) {
			t.Errorf("key %q: %d %s, want %d", key, rec.Code, rec.Body, want)
		}
	}
}

func TestPushEndpoint(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://fcm.googleapis.com/fcm/send/abc":                true,
		"https://updates.push.services.mozilla.com/wpush/v2/abc": true,
		"https://web.push.apple.com/abc":                         true,
		"https://wns2-par02p.notify.windows.com/w/?token=abc":    true,
		"http://fcm.googleapis.com/fcm/send/abc":                 false,
		"https://fcm.googleapis.com:8080/abc":                    false,
		"https://fcm.googleapis.com@localhost/abc":               false,
		"https://evilpush.apple.com.example.com/abc":             false,
		"https://notpush.apple.com/abc":                          false,
		"https://127.0.0.1/healthz":                              false,
		"":                                                       false,
	} {
		if got := pushEndpoint(raw); got != want {
			t.Errorf("%q: %v, want %v", raw, got, want)
		}
	}
}
