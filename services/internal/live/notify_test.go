package live

import (
	"slices"
	"testing"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/event"
	"github.com/ssuleimenovv/flowscore/services/internal/flow"
)

type told []Notice

func (t *told) Notify(n Notice) { *t = append(*t, n) }

// play runs a match through a Publisher and returns what it told of
func play(updates ...flow.Update) []Notice {
	p := NewPublisher(NewHub(), NewStore(), "m1", flow.DefaultParams())
	var got told
	p.UseNotifier(&got)
	p.Start(event.Match{ID: "m1", Home: event.Team{Name: "Everton"}})
	for _, u := range updates {
		p.update(u)
	}
	p.finish()
	return got
}

func caused(t event.Type, minute int) flow.Update {
	at := time.Duration(minute) * time.Minute
	return flow.Update{At: at, Cause: &event.Event{
		ID: string(t), Type: t, Side: event.Home, Player: "Beto", Period: 1, Elapsed: at,
	}}
}

func kinds(list []Notice) []string {
	var out []string
	for _, n := range list {
		out = append(out, n.Kind)
	}
	return out
}

func TestNotices(t *testing.T) {
	got := play(caused(event.Clock, 0), caused(event.Goal, 20), caused(event.Corner, 21), caused(event.RedCard, 30))
	if want := []string{"start", "goal", "red", "end"}; !slices.Equal(kinds(got), want) {
		t.Fatalf("told %v, want %v", kinds(got), want)
	}
	goal := got[1]
	if goal.Player != "Beto" || goal.Side != event.Home || goal.Minute != 20 || goal.Score.Home != 1 || goal.Match.Home.Name != "Everton" {
		t.Errorf("goal %+v", goal)
	}
}

// A server restarted in the middle of a match is sent its past first: that
// was told before the restart
func TestNoticesSkipThePast(t *testing.T) {
	got := play(caused(event.Goal, 20), caused(event.Clock, 40), caused(event.RedCard, 41))
	if want := []string{"red", "end"}; !slices.Equal(kinds(got), want) {
		t.Errorf("told %v, want %v", kinds(got), want)
	}
}

func TestNoticesOfJumps(t *testing.T) {
	updates := []flow.Update{caused(event.Clock, 0)}
	for minute := range 40 {
		home := 40.0
		switch {
		case minute >= 20:
			home = 58 // up by 18 and there to stay
		case minute == 19:
			home = 48 // up by 8 on the way
		}
		updates = append(updates, flow.Update{At: time.Duration(minute) * time.Minute, Home: home, Away: 40})
	}
	var jumps []Notice
	for _, n := range play(updates...) {
		if n.Kind == "jump" {
			jumps = append(jumps, n)
		}
	}
	// Minute 20 on the clock is the 20th played: 5 to 8 are reached there,
	// and 9 to 18 in the next one. None is told twice within twenty minutes.
	if len(jumps) != 2 {
		t.Fatalf("%d jumps, want 2: %+v", len(jumps), jumps)
	}
	first, second := jumps[0], jumps[1]
	if first.Minute != 20 || !slices.Equal(first.Thresholds, []int{5, 6, 7, 8}) {
		t.Errorf("first %+v", first)
	}
	if second.Minute != 21 || second.From != 40 || second.To != 58 || second.Thresholds[0] != 9 || len(second.Thresholds) != 10 {
		t.Errorf("second %+v", second)
	}
}
