package live

import (
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/event"
)

// Notice is something in a match worth a push notification.
type Notice struct {
	Kind   string // start, goal, red, jump or end
	Match  event.Match
	Score  Score
	Side   event.Side // whose goal, card or jump it is
	Player string     // "" when the source does not name them
	Minute int
	Added  int // minutes into stoppage time, 0 outside it

	// A jump: how Flow rose in ten minutes, and for which of the thresholds
	// people choose from this is the minute it got there
	From, To   float64
	Thresholds []int
}

// Notifier sends the notices on. It must not block: the match goes on.
type Notifier interface {
	Notify(Notice)
}

// UseNotifier makes the Publisher tell n of the moments of the match.
func (p *Publisher) UseNotifier(n Notifier) {
	p.notices.to = n
}

// The same as on the notifications page (web, notices.ts)
const (
	minThreshold = 5
	maxThreshold = 30
	jumpWindow   = 10 // a jump is counted over this many minutes
	jumpQuiet    = 20 // and the next one is not told sooner
)

// A server that joins a match later than this does not tell of its kick-off
const justStarted = 5 * time.Minute

// notices is what the Publisher keeps to tell of the moments of a match.
type notices struct {
	to     Notifier // nil without one
	match  event.Match
	minute int // the last one Flow was sent for

	// A server started in the middle of a match gets all of its past at once,
	// then the clock. Only what comes after the clock is news.
	caughtUp bool
	quiet    map[event.Side]map[int]int // by threshold: no jump before this minute
}

func (p *Publisher) startNotices(match event.Match) {
	p.notices = notices{
		to:    p.notices.to,
		match: match,
		quiet: map[event.Side]map[int]int{event.Home: {}, event.Away: {}},
	}
}

func (p *Publisher) notify(n Notice) {
	if p.notices.to == nil || !p.notices.caughtUp {
		return
	}
	n.Match = p.notices.match
	if s, ok := p.store.Get(p.matchID); ok {
		n.Score = s.Score
	}
	p.notices.to.Notify(n)
}

// notifyClock marks where the past ends, and tells of the kick-off.
func (p *Publisher) notifyClock(e event.Event) {
	if p.notices.caughtUp {
		return
	}
	p.notices.caughtUp = true
	if e.Period == 1 && e.Elapsed < justStarted {
		p.notify(Notice{Kind: "start"})
	}
}

func (p *Publisher) notifyEvent(e MatchEvent) {
	kinds := map[event.Type]string{event.Goal: "goal", event.RedCard: "red"}
	kind, ok := kinds[e.Type]
	if !ok {
		return
	}
	n := Notice{Kind: kind, Side: *e.Side, Minute: e.Minute}
	if e.AddedTime != nil {
		n.Added = *e.AddedTime
	}
	if e.Player != nil {
		n.Player = e.Player.Name
	}
	p.notify(n)
}

// notifyJumps looks at a minute once it is over, as Flow moves within it.
// The minutes of the past are looked at too: a jump told before a restart is
// not told again.
func (p *Publisher) notifyJumps(minute int) {
	over := p.notices.minute
	if minute == over {
		return
	}
	p.notices.minute = minute
	to, ok := p.history[over]
	from, before := p.history[over-jumpWindow]
	if !ok || !before {
		return
	}
	p.jump(event.Home, over, from.Home, to.Home)
	p.jump(event.Away, over, from.Away, to.Away)
}

func (p *Publisher) jump(side event.Side, minute int, from, to float64) {
	var reached []int
	quiet := p.notices.quiet[side]
	for t := minThreshold; t <= maxThreshold; t++ {
		if to-from >= float64(t) && minute >= quiet[t] {
			quiet[t] = minute + jumpQuiet
			reached = append(reached, t)
		}
	}
	if len(reached) > 0 {
		p.notify(Notice{Kind: "jump", Side: side, Minute: minute, From: from, To: to, Thresholds: reached})
	}
}
