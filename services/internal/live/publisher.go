package live

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/event"
	"github.com/ssuleimenovv/flowscore/services/internal/flow"
	"github.com/ssuleimenovv/flowscore/services/internal/insight"
	"github.com/ssuleimenovv/flowscore/services/internal/predict"
	"github.com/ssuleimenovv/flowscore/services/internal/xg"
)

// Publisher turns Flow updates of one match into contract messages for the hub
// and keeps the match snapshot in the store up to date.
// It runs in a single goroutine, so seq and history need no locking.
type Publisher struct {
	hub     *Hub
	store   *Store
	matchID string
	params  flow.Params
	seq     int64
	period  int
	stopped bool          // a live source stopped the clock: the break
	at      time.Duration // match time of the last update
	stats   *Stats
	history map[int]FlowValues // Flow at the end of each match minute

	// The outcome model, nil without one, and what it knows about the match
	model     *predict.Model
	market    *predict.Outcome // what the bookmakers think before kick-off, nil if unknown
	ratings   Ratings          // the current season's, nil to use the model's own
	rating    float64
	situation predict.Situation
	sent      Probabilities   // the chances viewers have, to send only a change
	xg        *xg.Model       // our xG model, nil without one
	lineups   *event.Lineups  // both teams' players, nil until the source has them
	before    *event.PreMatch // form, meetings and news, nil if the source has none

	// The analysis agent, nil without one; its answers come back on answers
	agent   *insight.Agent
	answers chan insight.Answer
	tenth   int // the last tenth minute the agent was asked about

	notices notices // the push notifications

}

func NewPublisher(hub *Hub, store *Store, matchID string, params flow.Params) *Publisher {
	return &Publisher{hub: hub, store: store, matchID: matchID, params: params, history: map[int]FlowValues{}}
}

// UseModel makes the Publisher predict the outcome with m (docs/PREDICTION.md).
func (p *Publisher) UseModel(m *predict.Model) {
	p.model = m
}

// Ratings are the team's strength this season: Rating returns the home
// team's minus the away team's, and false when it does not know them
type Ratings interface {
	Rating(home, away event.Team) (float64, bool)
}

// UseRatings makes the Publisher take the team's strength from r, and from
// the model's own ratings only for team r does not know
func (p *Publisher) UseRatings(r Ratings) {
	p.ratings = r
}

// UseMarket makes the chances before kick-off those of the bookmakers, and
// the live ones start from there. It comes before the ratings, which know
// only the season's xG, not the squads.
func (p *Publisher) UseMarket(o predict.Outcome) {
	p.market = &o
}

// UseXG makes the Publisher add our own xG to every shot it sends.
func (p *Publisher) UseXG(m *xg.Model) {
	p.xg = m
}

// UseLineups gives the match both teams' players. The source may send them
// again, with the changes since: they replace the ones before.
func (p *Publisher) UseLineups(l *event.Lineups) {
	p.lineups = l
	p.store.update(p.matchID, func(s *Snapshot) { s.Lineups = l })
}

// UsePreMatch gives the match what is known of it before kick-off: the
// teams' form, their meetings and the news.
func (p *Publisher) UsePreMatch(pm *event.PreMatch) {
	p.before = pm
	p.store.update(p.matchID, func(s *Snapshot) { s.PreMatch = pm })
}

// UseAgent makes the Publisher ask the agent a for an analysis at the key moment
func (p *Publisher) UseAgent(a *insight.Agent) {
	p.agent = a
	p.answers = make(chan insight.Answer, 4)
}

// Schedule registers the match before kick-off, with the pre-match chances,
// so the page can load it before anyone starts the replay.
func (p *Publisher) Schedule(match event.Match) {
	p.store.Schedule(match, p.seq)
	p.UseLineups(p.lineups)
	p.UsePreMatch(p.before)
	p.preMatch(match)
}

// Start puts the match at kick-off. seq keeps growing across replays, so a
// message of the previous replay that a client still holds counts as old.
func (p *Publisher) Start(match event.Match) {
	clear(p.history) // minutes of the previous replay
	p.period = 1
	p.stopped = false
	p.at = 0
	p.tenth = 0
	p.stats = NewStats()
	p.startNotices(match)
	p.store.Start(match, p.seq)
	p.UseLineups(p.lineups)
	p.UsePreMatch(p.before)
	p.preMatch(match)
}

// preMatch puts the chances before kick-off into the snapshot: they are both
// the current chances and the "before the match" line of the card.
func (p *Publisher) preMatch(match event.Match) {
	if p.model == nil {
		return
	}
	p.rating = p.model.Rating(match.Home.Name, match.Away.Name)
	if p.ratings != nil {
		if r, ok := p.ratings.Rating(match.Home, match.Away); ok {
			p.rating = r
		}
	}
	if p.market != nil {
		p.rating = p.model.RatingFor(*p.market)
	}
	p.situation = predict.Situation{Period: 1}
	p.sent = toPercents(p.model.Predict(p.rating, p.situation))
	prediction := Prediction{Current: p.sent, PreMatch: p.sent, Model: p.model.Name}
	outlook := p.outlook()
	p.store.update(p.matchID, func(s *Snapshot) {
		s.Prediction = &prediction
		s.Outlook = &outlook
	})
}

func (p *Publisher) outlook() Outlook {
	return Outlook{model: p.model, rating: p.rating, situation: p.situation}
}

// Run publishes the match started with Start until updates is closed. The
// agent's answers come in the same loop, so seq still needs no lock. Without
// an agent answers is nil, and a nil channel is never ready.
func (p *Publisher) Run(updates <-chan flow.Update) {
	for {
		select {
		case u, ok := <-updates:
			if !ok {
				p.finish()
				return
			}
			p.update(u)
		case a := <-p.answers:
			p.explain(a)
		}
	}
}

// update publishes one Flow update: the event behind it, the stats, the
// chances and Flow itself, then asks the agent if the moment is a key one.
func (p *Publisher) update(u flow.Update) {
	if u.Cause != nil && u.Cause.Period != p.period {
		if p.period == 1 {
			p.whistle(event.Halftime, "halftime")
		}
		p.period = u.Cause.Period
	}
	if u.Cause != nil && u.Cause.Type == event.Clock {
		p.stopped = u.Cause.Stopped
		p.notifyClock(*u.Cause)
	}

	if u.Cause != nil && !u.Cause.Type.Internal() {
		me := p.matchEvent(*u.Cause)
		p.emit("match.event", me, func(s *Snapshot) {
			s.Events = append(s.Events, me)
			if me.Type == event.Goal {
				addGoal(&s.Score, *me.Side)
			}
		})
		p.notifyEvent(me)
	}

	if u.Cause != nil && p.stats.Add(*u.Cause, p.modelXG(*u.Cause)) {
		ms := MatchStats{Stats: p.stats.Rows()}
		p.emit("match.stats", ms, func(s *Snapshot) { s.Stats = ms.Stats })
	}

	if u.Cause != nil {
		p.count(*u.Cause)
	}
	p.situation.Period = p.period
	p.situation.At = u.At
	p.predict()

	fu := p.flowUpdate(u)
	p.emit("flow.update", fu, func(s *Snapshot) {
		s.Flow = fu.Current
		s.Delta10 = fu.Delta10
		s.Factors = fu.Factors
		s.Points = upsertPoint(s.Points, fu.Point)
		s.At = u.At
		s.Period = p.period
		if s.Status == "halftime" && p.period > 1 && !p.stopped {
			s.Status = "live" // the second half has kicked off
		}
	})
	p.at = u.At
	p.notifyJumps(fu.Point.Minute)
	p.ask(u)
}

func (p *Publisher) finish() {
	p.whistle(event.Fulltime, "finished")
	p.notify(Notice{Kind: "end"})
	p.situation.Finished = true // the result is known: 100% for it
	p.predict()
}

// ask asks the agent about a key moment: a goal, a red card, every tenth
// minute. The key names the moment the same way in every replay, so the
// agent writes it once.
func (p *Publisher) ask(u flow.Update) {
	if p.agent == nil {
		return
	}
	var moment string
	if c := u.Cause; c != nil && (c.Type == event.Goal || c.Type == event.RedCard) {
		moment = string(c.Type) + ":" + c.ID
	} else if tenth := int(u.At.Minutes()) / 10 * 10; tenth > p.tenth {
		p.tenth = tenth
		moment = fmt.Sprintf("m%d", tenth)
	} else {
		return
	}

	snap, ok := p.store.Get(p.matchID)
	if !ok || snap.Prediction == nil {
		return // the brief needs the chances
	}
	p.agent.Ask(briefOf(snap, p.matchID+":"+moment), p.answers)
}

// explain sends the analysis to the viewers. The replays are the same match,
// so an answer asked in the last round still tells the truth, unless it is
// about a moment this round has not reached yet.
func (p *Publisher) explain(a insight.Answer) {
	if a.Minute > int(p.at.Minutes()) {
		return
	}
	e := Explanation{Title: a.Text.Title, Text: a.Text.Text, Minute: a.Minute, GeneratedAt: time.Now().UTC()}
	p.emit("insight.update", e, func(s *Snapshot) { s.Explanation = &e })
}

// count keeps the goals and red cards the outcome model needs.
func (p *Publisher) count(e event.Event) {
	s := &p.situation
	switch {
	case e.Type == event.Goal && e.Side == event.Home:
		s.HomeGoals++
	case e.Type == event.Goal && e.Side == event.Away:
		s.AwayGoals++
	case e.Type == event.RedCard && e.Side == event.Home:
		s.HomeReds++
	case e.Type == event.RedCard && e.Side == event.Away:
		s.AwayReds++
	}
}

// predict sends the chances when a whole percent of them has changed. The
// model is cheap, but a message every tick with the same numbers is not.
func (p *Publisher) predict() {
	if p.model == nil {
		return
	}

	// The simulator starts from this moment, so it moves on every update
	outlook := p.outlook()
	p.store.update(p.matchID, func(s *Snapshot) { s.Outlook = &outlook })
	now := toPercents(p.model.Predict(p.rating, p.situation))
	if now == p.sent {
		return
	}
	p.sent = now
	p.emit("prediction.update", now, func(s *Snapshot) {
		if s.Prediction != nil {
			s.Prediction.Current = now
		}
	})
}

// whistle ends a half or the match: a timeline event without a side that
// also changes the match status, so viewers learn it without a reload.
func (p *Publisher) whistle(t event.Type, status string) {
	minute, added := minuteOf(p.period, p.at)
	me := MatchEvent{ID: p.matchID + ":" + string(t), Type: t, Minute: minute, AddedTime: added}
	p.emit("match.event", me, func(s *Snapshot) {
		s.Events = append(s.Events, me)
		s.Status = status
		if t == event.Halftime {
			score := s.Score
			s.Halftime = &score
		}
	})
}

func (p *Publisher) flowUpdate(u flow.Update) FlowUpdate {
	minute := int(u.At.Minutes()) + 1
	current := FlowValues{Home: u.Home, Away: u.Away}
	p.history[minute] = current

	before := p.history[minute-10] // zero before the 11th minute
	return FlowUpdate{
		Current: current,
		Delta10: FlowValues{Home: current.Home - before.Home, Away: current.Away - before.Away},
		Point:   FlowPoint{Minute: minute, Home: current.Home, Away: current.Away},
		Clock:   ClockOf(p.period, u.At, time.Now().UTC()),
		Factors: toFactors(u.Factors),
	}
}

func (p *Publisher) matchEvent(e event.Event) MatchEvent {
	minute, added := minuteOf(e.Period, e.Elapsed)
	_, impact := p.params.Weight(e)

	me := MatchEvent{
		ID:         e.ID,
		Type:       e.Type,
		Side:       &e.Side,
		Minute:     minute,
		AddedTime:  added,
		XG:         e.XG,
		ModelXG:    p.modelXG(e),
		Position:   e.Pos,
		FlowImpact: &impact,
	}
	if e.Player != "" {
		me.Player = &PersonRef{ID: e.PlayerID, Name: e.Player}
	}
	return me
}

// The xG model measures in StatsBomb's yards; event.Position is 0–100
const (
	pitchLength = 120.0
	pitchWidth  = 80.0
)

// modelXG is our model's xG of a shot, nil for other events, an own goal or
// without the model.
func (p *Publisher) modelXG(e event.Event) *float64 {
	shot := e.Type == event.ShotOnTarget || e.Type == event.ShotOffTarget ||
		e.Type == event.ShotBlocked || (e.Type == event.Goal && !e.OwnGoal)
	if p.xg == nil || !shot || e.Pos == nil {
		return nil
	}
	v := p.xg.XG(xg.Shot{
		X:         e.Pos.X / 100 * pitchLength,
		Y:         e.Pos.Y / 100 * pitchWidth,
		Header:    e.Header,
		Situation: xg.Situation(e.Situation),
	})
	return &v
}

// emit records the change in the store first and only then sends the message,
// so a snapshot is never behind a message a client has already received.
func (p *Publisher) emit(kind string, data any, apply func(*Snapshot)) {
	p.seq++
	seq := p.seq
	p.store.update(p.matchID, func(s *Snapshot) {
		apply(s)
		s.Seq = seq
	})

	msg, err := json.Marshal(Message{
		Type:    kind,
		MatchID: p.matchID,
		Seq:     seq,
		SentAt:  time.Now().UTC(),
		Data:    data,
	})
	if err != nil {
		log.Printf("marshal %s: %v", kind, err)
		return
	}
	p.hub.Publish(p.matchID, msg)
}

func addGoal(score *Score, side event.Side) {
	if side == event.Home {
		score.Home++
	} else {
		score.Away++
	}
}
