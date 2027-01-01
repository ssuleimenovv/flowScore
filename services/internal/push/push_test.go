package push

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	webpush "github.com/SherClockHolmes/webpush-go"

	"github.com/ssuleimenovv/flowscore/services/internal/db"
	"github.com/ssuleimenovv/flowscore/services/internal/event"
	"github.com/ssuleimenovv/flowscore/services/internal/live"
)

var match = event.Match{
	ID:   "m1",
	Home: event.Team{ID: "368", Name: "Everton"},
	Away: event.Team{ID: "382", Name: "Manchester City"},
}

func TestMessageOf(t *testing.T) {
	for _, tt := range []struct {
		notice      live.Notice
		title, body string
	}{
		{live.Notice{Kind: "start"}, "Матч начался", "Everton — Manchester City"},
		{live.Notice{Kind: "goal", Side: event.Away, Player: "Haaland", Score: live.Score{Away: 1}, Minute: 34},
			"Гол Manchester City", "Haaland · Everton 0:1 Manchester City · 34′"},
		{live.Notice{Kind: "red", Side: event.Home, Minute: 45, Added: 2},
			"Красная карточка Everton", "Everton — Manchester City · 45+2′"},
		{live.Notice{Kind: "jump", Side: event.Away, From: 47.6, To: 71.2, Minute: 38},
			"Скачок Flow: Manchester City", "48 → 71 за 10 минут · Everton — Manchester City · 38′"},
		{live.Notice{Kind: "end", Score: live.Score{Home: 2, Away: 1}}, "Матч окончен", "Everton 2:1 Manchester City"},
	} {
		tt.notice.Match = match
		got := messageOf(tt.notice)
		if got.Title != tt.title || got.Body != tt.body || got.URL != "/matches/m1" {
			t.Errorf("%s: %+v, want %q and %q", tt.notice.Kind, got, tt.title, tt.body)
		}
	}
}

func TestWants(t *testing.T) {
	b := db.PushSubscription{Jumps: true, Matches: true, Threshold: 15}
	for _, tt := range []struct {
		notice live.Notice
		want   bool
	}{
		{live.Notice{Kind: "start"}, true},
		{live.Notice{Kind: "goal"}, false},
		{live.Notice{Kind: "jump", Thresholds: []int{14, 15}}, true},
		{live.Notice{Kind: "jump", Thresholds: []int{5, 6}}, false}, // too small for them
	} {
		if got := wants(b, tt.notice); got != tt.want {
			t.Errorf("%+v: %v, want %v", tt.notice, got, tt.want)
		}
	}
}

func TestKeysCheck(t *testing.T) {
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	if err := (Keys{Public: public, Private: private}).Check(); err != nil {
		t.Errorf("a good pair: %v", err)
	}
	if (Keys{Public: private, Private: public}).Check() == nil {
		t.Error("the two swapped passed")
	}
}

// fakeBrowsers is the push_subscriptions table
type fakeBrowsers struct {
	list      []db.PushSubscription
	asked     []string
	forgotten []string
}

func (f *fakeBrowsers) Following(_ context.Context, teamIDs ...string) ([]db.PushSubscription, error) {
	f.asked = teamIDs
	return f.list, nil
}

func (f *fakeBrowsers) Forget(_ context.Context, endpoint string) error {
	f.forgotten = append(f.forgotten, endpoint)
	return nil
}

func TestSend(t *testing.T) {
	var mu sync.Mutex
	var got []string
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		got = append(got, r.URL.Path)
		if !strings.HasPrefix(r.Header.Get("Authorization"), "vapid t=") || r.Header.Get("TTL") != "1800" {
			t.Errorf("headers %v", r.Header)
		}
		if r.URL.Path == "/gone" {
			w.WriteHeader(http.StatusGone)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer service.Close()

	browser := func(path string, goals bool) db.PushSubscription {
		key, err := ecdh.P256().GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return db.PushSubscription{
			Endpoint: service.URL + path, Goals: goals,
			P256dh: base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()),
			Auth:   base64.RawURLEncoding.EncodeToString(make([]byte, 16)),
		}
	}
	store := &fakeBrowsers{list: []db.PushSubscription{browser("/on", true), browser("/off", false), browser("/gone", true)}}
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	s := NewSender(ctx, store, Keys{Public: public, Private: private}, "https://flowscore.test")
	s.send(live.Notice{Kind: "goal", Match: match})

	slices.Sort(got)
	if !slices.Equal(got, []string{"/gone", "/on"}) {
		t.Errorf("sent to %v, want /gone and /on", got)
	}
	if !slices.Equal(store.forgotten, []string{service.URL + "/gone"}) {
		t.Errorf("forgot %v", store.forgotten)
	}
	if !slices.Equal(store.asked, []string{"368", "382"}) {
		t.Errorf("asked for the followers of %v", store.asked)
	}

	// The server is stopping: the match it was playing has not ended
	stop()
	s.Notify(live.Notice{Kind: "end", Match: match})
	if len(s.queue) != 0 {
		t.Error("a notice taken after the stop")
	}
}
