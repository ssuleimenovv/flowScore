package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/ssuleimenovv/flowscore/services/internal/event"
	"github.com/ssuleimenovv/flowscore/services/internal/provider/espn"
	"github.com/ssuleimenovv/flowscore/services/internal/season"
)

// athletes is a fake espn.Client
type athletes struct {
	athlete espn.Athlete
	err     error
}

func (a athletes) Athlete(context.Context, string) (espn.Athlete, error) {
	return a.athlete, a.err
}

func TestPlayer(t *testing.T) {
	l := premierLeague()
	// He scored twice in the first round and came on in the second
	l.Games[0].Flow.Players = []season.PlayerMatch{{ID: "9", Side: event.Home, Starter: true, Minutes: 90, Goals: 2, XG: 1.3}}
	l.Games[1].Flow.Players = []season.PlayerMatch{{ID: "9", Side: event.Away, Minutes: 20}}
	// The first has the places of its shots, the second not: no xG for it
	l.Games[0].Flow.XGKnown = true
	// Arsenal's colours, on the scoreboard of the first game
	l.Games[0].Home.Colors = []string{"db0007", "ffffff"}
	espnPlayer := athletes{athlete: espn.Athlete{
		ID: "9", Name: "Haaland", Jersey: "9", Position: "forward",
		Team: &event.Team{ID: "ARS", Code: "ARS", Name: "ARS"},
	}}
	mux := http.NewServeMux()
	RegisterPlayers(mux, seasons{"eng.1": l}, espnPlayer, []string{"eng.1"})

	var p playerPage
	getLeague(t, mux, "/api/v1/players/9", http.StatusOK, &p)
	if p.Player.Name != "Haaland" || p.Player.Team == nil || p.Player.Team.ID != "ARS" {
		t.Errorf("player %+v", p.Player)
	}
	if !slices.Equal(p.Colors, []string{"db0007", "ffffff"}) {
		t.Errorf("colours %v", p.Colors)
	}
	if len(p.Matches) != 2 {
		t.Fatalf("%d matches, want 2", len(p.Matches))
	}
	// The newest first
	if p.Matches[0].ID != "2" || p.Matches[0].Starter || p.Matches[0].Minutes != 20 || p.Matches[0].XG != nil {
		t.Errorf("came on: %+v", p.Matches[0])
	}
	if p.Matches[1].Goals != 2 || p.Matches[1].XG == nil || *p.Matches[1].XG != 1.3 || p.Matches[1].Score == nil {
		t.Errorf("scored twice: %+v", p.Matches[1])
	}
}

func TestPlayerFlow(t *testing.T) {
	l := premierLeague()
	// Arsenal had 70 and 50: 60 on average. With him 80 over 90 minutes, then
	// 30 over 30.
	l.Games[0].Flow.XGKnown, l.Games[1].Flow.XGKnown = true, true
	l.Games[0].Flow.Players = []season.PlayerMatch{{ID: "9", Side: event.Home, Minutes: 90, Flow: 80, FlowKnown: true}}
	l.Games[1].Flow.Players = []season.PlayerMatch{
		{ID: "1", Side: event.Away, Minutes: 95},
		{ID: "9", Side: event.Away, Minutes: 30, Flow: 30, FlowKnown: true},
	}
	// A cup match with the goals only: neither his Flow nor the team's counts
	cup := game("9", 1, "post", "ARS", "LEE", "1", "0", &season.MatchFlow{
		Home: 5, Players: []season.PlayerMatch{{ID: "9", Side: event.Home, Minutes: 90, Flow: 5, FlowKnown: true}},
	})
	// And one for the club he left, which had 20 in its only match
	old := game("8", 1, "post", "AVL", "LEE", "1", "0", &season.MatchFlow{
		Home: 20, XGKnown: true,
		Players: []season.PlayerMatch{{ID: "9", Side: event.Home, Minutes: 90, Flow: 24, FlowKnown: true}},
	})
	l.Games = append(l.Games, cup, old)
	get := func(club string) playerPage {
		mux := http.NewServeMux()
		a := athletes{athlete: espn.Athlete{ID: "9", Team: &event.Team{ID: club}}}
		RegisterPlayers(mux, seasons{"eng.1": l}, a, []string{"eng.1"})
		var p playerPage
		getLeague(t, mux, "/api/v1/players/9", http.StatusOK, &p)
		return p
	}

	p := get("ARS")
	want := map[string]float64{"1": 20, "2": -30, "8": 4}
	for _, m := range p.Matches {
		change, known := want[m.ID]
		if known != (m.Flow != nil) || known != (m.FlowChange != nil) {
			t.Errorf("match %s: flow %v, change %v", m.ID, m.Flow, m.FlowChange)
		} else if known && *m.FlowChange != change {
			t.Errorf("match %s: change %v, want %v", m.ID, *m.FlowChange, change)
		}
	}
	// (20·90 − 30·30) / 120
	if p.Flow == nil || *p.Flow != (playerFlow{Change: 7.5, Minutes: 120, TeamMinutes: 185}) {
		t.Errorf("season %+v", p.Flow)
	}
	if p := get("CHE"); p.Flow != nil {
		t.Errorf("a season at a club he has not played for: %+v", p.Flow)
	}
}

func TestPlayerFails(t *testing.T) {
	notFound := athletes{err: fmt.Errorf("GET: %w", espn.ErrNotFound)}
	mux := http.NewServeMux()
	RegisterPlayers(mux, seasons{}, notFound, []string{"eng.1"})
	getLeague(t, mux, "/api/v1/players/1", http.StatusNotFound, nil)

	down := athletes{err: errors.New("503")}
	mux = http.NewServeMux()
	RegisterPlayers(mux, seasons{}, down, []string{"eng.1"})
	getLeague(t, mux, "/api/v1/players/1", http.StatusBadGateway, nil)
}
