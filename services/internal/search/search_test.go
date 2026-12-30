package search

import (
	"testing"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/event"
	"github.com/ssuleimenovv/flowscore/services/internal/provider/espn"
	"github.com/ssuleimenovv/flowscore/services/internal/season"
)

var (
	chelsea = event.Team{ID: "363", Name: "Chelsea"}
	arsenal = event.Team{ID: "359", Name: "Arsenal"}
	city    = event.Team{ID: "382", Name: "Manchester City"}
	united  = event.Team{ID: "360", Name: "Manchester United"}
)

func match(id string, day int, state string, home, away event.Team, players ...season.PlayerMatch) season.Game {
	g := season.Game{Game: espn.Game{
		ID: id, State: state, Start: time.Date(2026, 12, day, 15, 0, 0, 0, time.UTC),
		Home: espn.Side{Team: home, Colors: []string{"c" + home.ID}}, Away: espn.Side{Team: away},
	}}
	if state == "post" {
		g.Flow = &season.MatchFlow{Players: players}
	}
	return g
}

func index() *Index {
	palmer := season.PlayerMatch{ID: "10", Name: "Cole Palmer", Number: "10", Role: "midfielder", Side: event.Home, Goals: 1, Minutes: 90}
	neto := season.PlayerMatch{ID: "7", Name: "Pedro Neto", Number: "7", Side: event.Home, Minutes: 90}
	// Sterling left Chelsea for Arsenal in the middle of the season
	before := season.PlayerMatch{ID: "17", Name: "Raheem Sterling", Number: "17", Role: "forward", Side: event.Home, Goals: 1, Minutes: 60}
	after := before
	after.Side, after.Number = event.Away, "30"
	return Build([]season.League{
		{
			ID: "eng.1",
			Table: espn.Table{Rows: []espn.Standing{
				{Rank: 1, Team: city}, {Rank: 2, Team: arsenal}, {Rank: 3, Team: united}, {Rank: 4, Team: chelsea},
			}},
			Games: []season.Game{
				match("1", 1, "post", chelsea, city, neto, palmer, before),
				match("2", 8, "post", united, arsenal, after),
				match("3", 20, "pre", arsenal, chelsea),
				match("4", 15, "pre", chelsea, united),
			},
		},
		// A cup has a table too, of its own
		{ID: "uefa.champions", Table: espn.Table{Rows: []espn.Standing{{Rank: 9, Team: chelsea}}}},
	}, func(id string) string {
		return map[string]string{"eng.1": "Премьер-лига", "uefa.champions": "Лига чемпионов"}[id]
	})
}

func TestFindTeam(t *testing.T) {
	r := index().Find("chel")
	if len(r.Teams) != 1 || r.Teams[0].ID != "363" || r.Teams[0].LeagueID != "eng.1" || r.Teams[0].Rank != 4 || len(r.Teams[0].Colors) != 1 {
		t.Fatalf("teams %+v", r.Teams)
	}
	// Whoever did most first; Sterling is no longer there
	if len(r.Squad) != 2 || r.Squad[0].Name != "Cole Palmer" || r.Squad[1].Name != "Pedro Neto" {
		t.Errorf("squad %+v", r.Squad)
	}
	// To come, the soonest first, then the ones over
	var ids string
	for _, m := range r.Matches {
		ids += m.ID
	}
	if ids != "431" {
		t.Errorf("matches %q, want 431", ids)
	}
	if len(r.Players) != 0 || len(r.Leagues) != 0 {
		t.Errorf("players %+v, leagues %+v", r.Players, r.Leagues)
	}
}

func TestFindBiggerFirst(t *testing.T) {
	r := index().Find("man")
	if len(r.Teams) != 2 || r.Teams[0].ID != "382" || r.Teams[1].ID != "360" {
		t.Errorf("teams %+v", r.Teams)
	}
}

func TestFindBothSides(t *testing.T) {
	r := index().Find("arsenal chelsea")
	if len(r.Teams) != 0 || len(r.Matches) != 1 || r.Matches[0].ID != "3" {
		t.Errorf("teams %+v, matches %+v", r.Teams, r.Matches)
	}
}

func TestFindPlayer(t *testing.T) {
	r := index().Find("стерлинг")
	if len(r.Players) != 1 {
		t.Fatalf("players %+v", r.Players)
	}
	p := r.Players[0]
	if p.Team.ID != "359" || p.Number != "30" || p.Goals != 2 || p.Minutes != 120 || p.Role != "forward" {
		t.Errorf("at the last club, with the whole season: %+v", p)
	}
}

func TestFindLeague(t *testing.T) {
	for _, q := range []string{"премьер", "premier", "апл"} {
		if r := index().Find(q); len(r.Leagues) != 1 || r.Leagues[0].ID != "eng.1" {
			t.Errorf("%q: %+v", q, r.Leagues)
		}
	}
}

func TestFindNothing(t *testing.T) {
	for _, q := range []string{"Кайрат", "", " - "} {
		r := index().Find(q)
		if len(r.Teams)+len(r.Leagues)+len(r.Players)+len(r.Squad)+len(r.Matches) != 0 {
			t.Errorf("%q: %+v", q, r)
		}
	}
}
