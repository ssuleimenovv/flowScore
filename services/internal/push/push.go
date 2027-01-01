// Package push sends the moments of the matches to the browsers of the
// people who follow the teams.
package push

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"sync"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	"github.com/ssuleimenovv/flowscore/services/internal/db"
	"github.com/ssuleimenovv/flowscore/services/internal/live"
)

// Browsers has the browsers to send to: db.Push.
type Browsers interface {
	Following(ctx context.Context, teamIDs ...string) ([]db.PushSubscription, error)
	Forget(ctx context.Context, endpoint string) error
}

// Keys are the pair a push service knows this server by. The public one goes
// to the browsers, the private one signs every message.
type Keys struct {
	Public, Private string
}

// Check catches a key pasted wrong or the two swapped, which otherwise shows
// only when a message is refused.
func (k Keys) Check() error {
	raw, err := base64.RawURLEncoding.DecodeString(k.Private)
	if err != nil {
		return err
	}
	private, err := ecdh.P256().NewPrivateKey(raw)
	if err != nil {
		return err
	}
	if base64.RawURLEncoding.EncodeToString(private.PublicKey().Bytes()) != k.Public {
		return errors.New("the public key is not of this private key")
	}
	return nil
}

const (
	atOnce  = 8 // messages on their way at the same time
	waiting = 64
	// A phone switched on later than this does not hear of it any more
	keptFor = 30 * time.Minute
)

// Sender is a live.Notifier that sends the notices as push messages.
type Sender struct {
	ctx      context.Context
	browsers Browsers
	keys     Keys
	site     string // who sends, for the push services to reach
	client   *http.Client
	queue    chan live.Notice
}

// NewSender starts a Sender. It works until ctx is done.
func NewSender(ctx context.Context, browsers Browsers, keys Keys, site string) *Sender {
	s := &Sender{
		ctx:      ctx,
		browsers: browsers,
		keys:     keys,
		site:     site,
		client: &http.Client{
			Timeout: 10 * time.Second,
			// A push service answers itself: a redirect would lead elsewhere
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		queue: make(chan live.Notice, waiting),
	}
	go s.run()
	return s
}

// Notify queues the notice. A match cut short by the server stopping is no
// final whistle, so nothing is taken after that.
func (s *Sender) Notify(n live.Notice) {
	if s.ctx.Err() != nil {
		return
	}
	select {
	case s.queue <- n:
	default:
		log.Printf("push: too many waiting, %s of match %s dropped", n.Kind, n.Match.ID)
	}
}

func (s *Sender) run() {
	for {
		select {
		case n := <-s.queue:
			s.send(n)
		case <-s.ctx.Done():
			return
		}
	}
}

// send sends one notice to everyone it is for, and waits for all of them.
func (s *Sender) send(n live.Notice) {
	browsers, err := s.browsers.Following(s.ctx, teamsOf(n)...)
	if err != nil {
		log.Printf("push: %v", err)
		return
	}
	body, err := json.Marshal(messageOf(n))
	if err != nil {
		log.Printf("push: %v", err)
		return
	}

	var wg sync.WaitGroup
	slots := make(chan struct{}, atOnce)
	for _, b := range browsers {
		if !wants(b, n) {
			continue
		}
		slots <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			s.sendTo(b, body)
		}()
	}
	wg.Wait()
}

func (s *Sender) sendTo(b db.PushSubscription, body []byte) {
	res, err := webpush.SendNotificationWithContext(s.ctx, body,
		&webpush.Subscription{Endpoint: b.Endpoint, Keys: webpush.Keys{P256dh: b.P256dh, Auth: b.Auth}},
		&webpush.Options{
			HTTPClient:      s.client,
			Subscriber:      s.site,
			VAPIDPublicKey:  s.keys.Public,
			VAPIDPrivateKey: s.keys.Private,
			TTL:             int(keptFor.Seconds()),
			Urgency:         webpush.UrgencyHigh,
		})
	if err != nil {
		log.Printf("push: %v", err)
		return
	}
	res.Body.Close()
	switch {
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone:
		// The notifications were switched off in the browser itself
		if err := s.browsers.Forget(s.ctx, b.Endpoint); err != nil {
			log.Printf("push: %v", err)
		}
	case res.StatusCode >= 300:
		log.Printf("push: %s answered %s", res.Request.URL.Host, res.Status)
	}
}

// teamsOf is whose followers the notice is for: a jump is of one team, the
// rest is of the match.
func teamsOf(n live.Notice) []string {
	if n.Kind == "jump" {
		return []string{teamOf(n).ID}
	}
	return []string{n.Match.Home.ID, n.Match.Away.ID}
}

// wants is whether the browser's settings let the notice through
func wants(b db.PushSubscription, n live.Notice) bool {
	switch n.Kind {
	case "jump":
		return b.Jumps && slices.Contains(n.Thresholds, b.Threshold)
	case "goal", "red":
		return b.Goals
	default:
		return b.Matches
	}
}
