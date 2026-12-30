// Package search finds teams, leagues, players and matches by name in the
// seasons the gateway has read, so it asks ESPN for nothing.
package search

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/event"
	"github.com/ssuleimenovv/flowscore/services/internal/season"
)

// Team is a club as its row in the results needs it
type Team struct {
	event.Team
	Colors   []string // ESPN's, the main one first; none when it gives none
	LeagueID string   // the league whose table has it; "" for a club met in the cups alone
	Rank     int      // its place there
}

// Player is one who got on the pitch this season
type Player struct {
	ID, Name string
	Number   string // in the last match; "" if unknown
	Role     string // what they start as most often; "" for one who only comes on
	Team     Team   // of the last match
	Goals    int
	Assists  int
	Minutes  int
}

// Match is one of the season's and the competition it is in
type Match struct {
	season.Game
	LeagueID string
}

// League is a competition by the name the screens give it
type League struct {
	ID, Name string
}

// Results are what a query found, the best first. Squad is the players of
// the first team, for a query that names a club.
type Results struct {
	Teams   []Team
	Leagues []League
	Players []Player
	Squad   []Player
	Matches []Match
}

// How many of each are enough: past these it is easier to type one more letter
const (
	maxTeams   = 8
	maxPlayers = 20
	maxMatches = 10 // to come, and as many over
)

// named is something with a name to look for
type named[T any] struct {
	value T
	words []word
}

// Index is the names of the seasons, ready to be searched. It does not
// change once built, so many can search it at once.
type Index struct {
	teams   []named[Team]
	leagues []named[League]
	players []named[Player]
	matches []named[Match]
}

// Build reads the names out of the seasons, given in the order the screens
// show the leagues
func Build(leagues []season.League, nameOf func(id string) string) *Index {
	x := &Index{}
	teams := map[string]Team{}
	for _, l := range leagues {
		x.leagues = append(x.leagues, named[League]{
			League{ID: l.ID, Name: nameOf(l.ID)}, wordsOf(nameOf(l.ID) + " " + leagueAliases[l.ID]),
		})
		// The leagues come before the cups, so the first table with a team is
		// its league's
		for _, row := range l.Table.Rows {
			if _, ok := teams[row.Team.ID]; !ok {
				teams[row.Team.ID] = Team{Team: row.Team, LeagueID: l.ID, Rank: row.Rank}
			}
		}
	}
	for _, l := range leagues {
		for _, g := range l.Games {
			for _, side := range []struct {
				team   event.Team
				colors []string
			}{{g.Home.Team, g.Home.Colors}, {g.Away.Team, g.Away.Colors}} {
				t, ok := teams[side.team.ID]
				if !ok {
					t.Team = side.team
				}
				if len(t.Colors) == 0 {
					t.Colors = side.colors
				}
				teams[side.team.ID] = t
			}
			x.matches = append(x.matches, named[Match]{
				Match{Game: g, LeagueID: l.ID}, slices.Concat(teamWords(g.Home.Team), teamWords(g.Away.Team)),
			})
		}
	}

	// In the order of the leagues and of their tables, the cups' clubs last:
	// a query that fits two clubs as well gives the bigger one first
	place := map[string]int{}
	for i, l := range leagues {
		place[l.ID] = i
	}
	for _, t := range slices.SortedFunc(maps.Values(teams), func(a, b Team) int {
		return cmp.Or(
			cmp.Compare(unknown(a.LeagueID), unknown(b.LeagueID)),
			cmp.Compare(place[a.LeagueID], place[b.LeagueID]),
			cmp.Compare(a.Rank, b.Rank), cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID),
		)
	}) {
		x.teams = append(x.teams, named[Team]{t, teamWords(t.Team)})
	}
	x.players = players(leagues, teams)
	return x
}

func unknown(leagueID string) int {
	if leagueID == "" {
		return 1
	}
	return 0
}

func teamWords(t event.Team) []word {
	return wordsOf(t.Name + " " + teamAliases[t.ID])
}

// players sums each player's season up, whoever did most first
func players(leagues []season.League, teams map[string]Team) []named[Player] {
	type career struct {
		Player
		last  time.Time
		roles map[string]int
	}
	all := map[string]*career{}
	for _, l := range leagues {
		for _, g := range l.Games {
			if g.Flow == nil {
				continue
			}
			for _, p := range g.Flow.Players {
				if p.ID == "" {
					continue
				}
				c := all[p.ID]
				if c == nil {
					c = &career{roles: map[string]int{}}
					c.ID = p.ID
					all[p.ID] = c
				}
				c.Goals += p.Goals
				c.Assists += p.Assists
				c.Minutes += p.Minutes
				if p.Role != "" {
					c.roles[p.Role]++
				}
				// Whoever changed clubs is at the last one
				if !g.Start.Before(c.last) {
					c.last = g.Start
					side := g.Home.Team.ID
					if p.Side == event.Away {
						side = g.Away.Team.ID
					}
					c.Name, c.Number, c.Team = p.Name, p.Number, teams[side]
				}
			}
		}
	}
	list := make([]named[Player], 0, len(all))
	for _, c := range all {
		for _, role := range slices.Sorted(maps.Keys(c.roles)) {
			if c.Role == "" || c.roles[role] > c.roles[c.Role] {
				c.Role = role
			}
		}
		list = append(list, named[Player]{c.Player, wordsOf(c.Name)})
	}
	slices.SortFunc(list, func(a, b named[Player]) int {
		x, y := a.value, b.value
		return cmp.Or(
			cmp.Compare(y.Goals+y.Assists, x.Goals+x.Assists),
			cmp.Compare(y.Minutes, x.Minutes), cmp.Compare(x.ID, y.ID),
		)
	})
	return list
}

// Find looks a query up
func (x *Index) Find(query string) Results {
	q := wordsOf(query)
	if len(q) == 0 {
		return Results{}
	}
	r := Results{
		Teams:   best(x.teams, q, maxTeams),
		Leagues: best(x.leagues, q, maxTeams),
		Players: best(x.players, q, maxPlayers),
		Matches: x.findMatches(q),
	}
	if len(r.Teams) > 0 {
		for _, p := range x.players {
			if p.value.Team.ID == r.Teams[0].ID && len(r.Squad) < maxPlayers {
				r.Squad = append(r.Squad, p.value)
			}
		}
	}
	return r
}

// best is the things a query fits, the ones it fits best first; those it
// fits as well stay in the order they are kept in
func best[T any](list []named[T], q []word, most int) []T {
	var found [none][]T
	for _, n := range list {
		if f := fitAll(q, n.words); f < none {
			found[f] = append(found[f], n.value)
		}
	}
	all := slices.Concat(found[:]...)
	return all[:min(most, len(all))]
}

// findMatches is the matches of the teams the query names, one or both: the
// one under way and the ones to come, the soonest first, then the ones over,
// the newest first. Only the best fit counts: "chelsea" is not about a club
// that sounds like it.
func (x *Index) findMatches(q []word) []Match {
	fits := make([]int, len(x.matches))
	top := none
	for i, m := range x.matches {
		fits[i] = fitAll(q, m.words)
		top = min(top, fits[i])
	}
	if top == none {
		return nil
	}
	var next, over []Match
	for i, m := range x.matches {
		if fits[i] != top {
			continue
		}
		if m.value.State == "post" {
			over = append(over, m.value)
		} else {
			next = append(next, m.value)
		}
	}
	byStart := func(a, b Match) int { return a.Start.Compare(b.Start) }
	slices.SortStableFunc(next, byStart)
	slices.SortStableFunc(over, func(a, b Match) int { return byStart(b, a) })
	return slices.Concat(next[:min(maxMatches, len(next))], over[:min(maxMatches, len(over))])
}
