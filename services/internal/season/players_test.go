package season

import (
	"testing"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/event"
	"github.com/ssuleimenovv/flowscore/services/internal/flow"
	"github.com/ssuleimenovv/flowscore/services/internal/xg"
)

func TestPlayers(t *testing.T) {
	at := func(minute int) *event.Moment {
		return &event.Moment{Period: 2, Elapsed: time.Duration(minute) * time.Minute}
	}
	l := &event.Lineups{
		Home: event.Lineup{Players: []event.Player{
			{ID: "9", Name: "Haaland", Starter: true, Off: at(70)},
			{ID: "47", Name: "Foden", Starter: true},
			{ID: "19", Name: "Marmoush", On: at(70)},
			{ID: "31", Name: "Ederson"}, // stayed on the bench
		}},
		Away: event.Lineup{Players: []event.Player{
			{ID: "4", Name: "van Dijk", Starter: true},
		}},
	}
	// As in ESPN's commentary: the name, no ID
	goal := event.Event{ID: "g1", Type: event.Goal, Side: event.Home, Player: "Haaland", Elapsed: 20 * time.Minute}
	events := []event.Event{
		{ID: "g1:key", Type: event.KeyPass, Side: event.Home, PlayerID: "47", Elapsed: 20 * time.Minute},
		goal,
		{ID: "s2", Type: event.ShotOffTarget, Side: event.Home, PlayerID: "9", Elapsed: 30 * time.Minute},
		// A key pass to a shot that missed is no assist
		{ID: "s3:key", Type: event.KeyPass, Side: event.Home, PlayerID: "47", Elapsed: 50 * time.Minute},
		{ID: "s3", Type: event.ShotBlocked, Side: event.Home, PlayerID: "19", Elapsed: 80 * time.Minute},
		// van Dijk's own goal: not a goal of his, not a shot
		{ID: "og", Type: event.Goal, OwnGoal: true, Side: event.Home, PlayerID: "4", Elapsed: 85 * time.Minute},
		{ID: "end", Type: event.Fulltime, Elapsed: 94 * time.Minute},
	}

	players := Players(events, l, nil, nil)
	if len(players) != 4 {
		t.Fatalf("%d players, want 4: the bench is left out", len(players))
	}
	haaland, foden, marmoush, vanDijk := players[0], players[1], players[2], players[3]
	if haaland.Minutes != 70 || haaland.Goals != 1 || haaland.Shots != 2 || haaland.OnTarget != 1 {
		t.Errorf("Haaland %+v", haaland)
	}
	if foden.Minutes != 94 || foden.Assists != 1 {
		t.Errorf("Foden %+v", foden)
	}
	if marmoush.Starter || marmoush.Minutes != 24 || marmoush.Shots != 1 || marmoush.OnTarget != 0 {
		t.Errorf("Marmoush %+v", marmoush)
	}
	if vanDijk.Side != event.Away || vanDijk.Goals != 0 || vanDijk.Shots != 0 {
		t.Errorf("van Dijk %+v", vanDijk)
	}

	if Players(events, nil, nil, nil) != nil {
		t.Error("players without lineups")
	}
}

func TestFlowWith(t *testing.T) {
	sample := func(period, minute int, home float64) flow.Sample {
		return flow.Sample{Period: period, At: time.Duration(minute) * time.Minute, Home: home, Away: 100 - home}
	}
	// The first half ran to 45+2, which is later on the clock than the start
	// of the second
	samples := []flow.Sample{sample(1, 45, 10), sample(1, 46, 20), sample(1, 47, 30), sample(2, 46, 60), sample(2, 47, 80)}
	halfTime := &event.Moment{Period: 2, Elapsed: 45 * time.Minute}
	for name, tt := range map[string]struct {
		player event.Player
		side   event.Side
		want   float64
		known  bool
	}{
		"the whole match":    {event.Player{Starter: true}, event.Home, 40, true},
		"away":               {event.Player{Starter: true}, event.Away, 60, true},
		"off at half-time":   {event.Player{Starter: true, Off: halfTime}, event.Home, 20, true},
		"on at half-time":    {event.Player{On: halfTime}, event.Home, 70, true},
		"on at the very end": {event.Player{On: &event.Moment{Period: 2, Elapsed: 47 * time.Minute}}, event.Home, 0, false},
	} {
		if got, known := flowWith(tt.player, tt.side, samples); got != tt.want || known != tt.known {
			t.Errorf("%s: %v, %v; want %v, %v", name, got, known, tt.want, tt.known)
		}
	}
}

// ESPN's commentary of a cup match has the goals only, with no places on
// the pitch: its xG is unknown, not 0
func TestXGKnown(t *testing.T) {
	model := &xg.Model{Name: "test", Intercept: -1, Weights: xg.Weights{Distance: -0.1}}
	placed := event.Event{Type: event.ShotOnTarget, Side: event.Home, Pos: &event.Position{X: 90, Y: 50}}
	cupGoal := event.Event{Type: event.Goal, Side: event.Home}

	f := Measure([]event.Event{placed}, flow.Params{}, model)
	if !f.XGKnown || f.XGHome <= 0 {
		t.Errorf("a placed shot: %v, %.2f", f.XGKnown, f.XGHome)
	}
	if f := Measure([]event.Event{placed, cupGoal}, flow.Params{}, model); f.XGKnown || f.XGHome != 0 {
		t.Errorf("a goal with no place: %v, %.2f", f.XGKnown, f.XGHome)
	}
	if f := Measure([]event.Event{placed}, flow.Params{}, nil); f.XGKnown {
		t.Error("xG known without a model")
	}
	// An own goal is no shot of the team: its place does not matter
	if f := Measure([]event.Event{placed, {Type: event.Goal, OwnGoal: true}}, flow.Params{}, model); !f.XGKnown {
		t.Error("an own goal with no place")
	}
}
