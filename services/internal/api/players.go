package api

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/event"
	"github.com/ssuleimenovv/flowscore/services/internal/live"
	"github.com/ssuleimenovv/flowscore/services/internal/photo"
	"github.com/ssuleimenovv/flowscore/services/internal/provider/espn"
	"github.com/ssuleimenovv/flowscore/services/internal/season"
)

// Athletes is where a player's club, number and line come from: espn.Client
type Athletes interface {
	Athlete(ctx context.Context, id string) (espn.Athlete, error)
}

// A player changes club in the transfer windows only
const athleteFor = 6 * time.Hour

// RegisterPlayers adds the player route of api/openapi.yaml: who the player
// is, from ESPN, and their season in our matches, in every competition the
// gateway follows.
func RegisterPlayers(mux *http.ServeMux, seasons Seasons, athletes Athletes, ids []string) {
	kept := newCache(athleteFor, func(ctx context.Context, _, id string) (espn.Athlete, error) {
		return athletes.Athlete(ctx, id)
	})
	mux.HandleFunc("GET /api/v1/players/{playerId}", playerHandler(seasons, kept, ids))
}

type playerInfo struct {
	ID       string       `json:"id"`
	Name     string       `json:"name"`
	Number   string       `json:"number"`   // "" when ESPN gives none
	Position string       `json:"position"` // goalkeeper, defender, midfielder or forward; "" for none
	Age      int          `json:"age"`
	Country  string       `json:"country"`
	Team     *team        `json:"team"`  // null for a player without a club
	Photo    *photo.Photo `json:"photo"` // null when Commons has none
}

type playerMatch struct {
	ID        string      `json:"id"`
	LeagueID  string      `json:"leagueId"`
	League    string      `json:"league"`
	KickoffAt time.Time   `json:"kickoffAt"`
	Home      team        `json:"home"`
	Away      team        `json:"away"`
	Score     *live.Score `json:"score"`
	Side      event.Side  `json:"side"` // the player's team
	Starter   bool        `json:"starter"`
	Minutes   int         `json:"minutes"`
	Goals     int         `json:"goals"`
	Assists   int         `json:"assists"`
	Shots     int         `json:"shots"`
	OnTarget  int         `json:"onTarget"`
	XG        *float64    `json:"xg"` // our model's; null when the source gave no places of the shots
	// The team's Flow over the player's minutes, and how far that is from the
	// team's average of the season; null when the match's Flow says little, as
	// with a cup's commentary of the goals only, or with no whole minute played
	Flow       *float64 `json:"flow"`
	FlowChange *float64 `json:"flowChange"`
}

// playerFlow is the player's season at their club. Someone who is always on
// the pitch makes the average he is measured against, so his change is near
// 0 whatever he does: the minutes tell how much of the season that is.
type playerFlow struct {
	Change      float64 `json:"change"`      // flowChange averaged over the minutes
	Minutes     int     `json:"minutes"`     // the player's
	TeamMinutes int     `json:"teamMinutes"` // the club's, in the same matches and the ones he missed
}

type playerPage struct {
	Player  playerInfo    `json:"player"`
	Colors  []string      `json:"colors"`  // the club's, as on its page; [] for none
	Flow    *playerFlow   `json:"flow"`    // null without a club, or a match for it with a known Flow
	Matches []playerMatch `json:"matches"` // the ones the player got on the pitch in, newest first
}

// playerHandler answers 404 for a player ESPN does not know, and 502 when
// ESPN does not answer and nothing was kept
func playerHandler(seasons Seasons, kept *cache[espn.Athlete], ids []string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("playerId")
		a, err := kept.get(r.Context(), "", id)
		switch {
		case errors.Is(err, espn.ErrNotFound):
			writeProblem(w, http.StatusNotFound, "Player not found")
			return
		case err != nil:
			writeProblem(w, http.StatusBadGateway, "ESPN did not give the player")
			return
		}
		p := playerPage{
			Player: playerInfo{
				ID: a.ID, Name: a.Name, Number: a.Jersey, Position: a.Position, Age: a.Age, Country: a.Country,
				Photo: photo.Of(a.ID),
			},
			Colors:  []string{},
			Matches: []playerMatch{},
		}
		if a.Team != nil {
			t := toTeam(*a.Team)
			p.Player.Team = &t
		}
		var games []season.Game // of every competition, for the teams' averages
		for _, lid := range ids {
			l, ok := seasons.League(lid)
			if !ok {
				continue
			}
			games = append(games, l.Games...)
			for _, g := range l.Games {
				if m, ok := playerMatchOf(g, l.ID, id); ok {
					p.Matches = append(p.Matches, m)
				}
				// The club's colours from any scoreboard that has the club
				if a.Team != nil && len(p.Colors) == 0 {
					p.Colors = colorsOf(g, a.Team.ID)
				}
			}
		}
		slices.SortStableFunc(p.Matches, func(a, b playerMatch) int { return b.KickoffAt.Compare(a.KickoffAt) })
		addFlowChange(p.Matches, games)
		if a.Team != nil {
			p.Flow = playerFlowOf(p.Matches, games, a.Team.ID)
		}
		writeJSON(w, http.StatusOK, p)
	}
}

// addFlowChange sets each match's flowChange: against the average of the
// team the player was in then, which for a transferred one is not always
// the club of today
func addFlowChange(matches []playerMatch, games []season.Game) {
	averages := map[string]float64{} // by team ID
	for i := range matches {
		m := &matches[i]
		if m.Flow == nil {
			continue
		}
		id := m.teamID()
		if _, ok := averages[id]; !ok {
			averages[id] = averageFlow(games, id)
		}
		change := *m.Flow - averages[id]
		m.FlowChange = &change
	}
}

// averageFlow is a team's Flow over its matches with a full commentary. It
// is asked only for a team that has one.
func averageFlow(games []season.Game, teamID string) float64 {
	total, n := 0.0, 0
	for _, g := range games {
		if g.Flow == nil || !g.Flow.XGKnown {
			continue
		}
		switch teamID {
		case g.Home.Team.ID:
			total += g.Flow.Home
		case g.Away.Team.ID:
			total += g.Flow.Away
		default:
			continue
		}
		n++
	}
	return total / float64(max(n, 1))
}

// playerFlowOf adds up the player's matches for the club; nil without any
func playerFlowOf(matches []playerMatch, games []season.Game, teamID string) *playerFlow {
	var f playerFlow
	for _, m := range matches {
		if m.FlowChange != nil && m.teamID() == teamID {
			f.Change += *m.FlowChange * float64(m.Minutes)
			f.Minutes += m.Minutes
		}
	}
	if f.Minutes == 0 {
		return nil
	}
	f.Change /= float64(f.Minutes)
	for _, g := range games {
		if g.Flow != nil && g.Flow.XGKnown && (g.Home.Team.ID == teamID || g.Away.Team.ID == teamID) {
			f.TeamMinutes += matchMinutes(g.Flow.Players)
		}
	}
	return &f
}

// matchMinutes is how long a match was: the minutes of whoever played all
// of it, a goalkeeper as a rule
func matchMinutes(players []season.PlayerMatch) int {
	longest := 0
	for _, p := range players {
		longest = max(longest, p.Minutes)
	}
	return longest
}

// teamID is the team the player was in
func (m playerMatch) teamID() string {
	if m.Side == event.Home {
		return m.Home.ID
	}
	return m.Away.ID
}

// playerMatchOf is a match as the player's page lists it; false for one the
// player did not get on the pitch in, or the season has not read
func playerMatchOf(g season.Game, leagueID, playerID string) (playerMatch, bool) {
	if g.Flow == nil {
		return playerMatch{}, false
	}
	i := slices.IndexFunc(g.Flow.Players, func(p season.PlayerMatch) bool { return p.ID == playerID })
	if i < 0 {
		return playerMatch{}, false
	}
	p := g.Flow.Players[i]
	m := playerMatch{
		ID: g.ID, LeagueID: leagueID, League: nameOf(leagueID), KickoffAt: g.Start,
		Home: toTeam(g.Home.Team), Away: toTeam(g.Away.Team), Score: scoreOf(g),
		Side: p.Side, Starter: p.Starter, Minutes: p.Minutes,
		Goals: p.Goals, Assists: p.Assists, Shots: p.Shots, OnTarget: p.OnTarget,
	}
	if g.Flow.XGKnown {
		m.XG = &p.XG
		if p.FlowKnown {
			m.Flow = &p.Flow
		}
	}
	return m, true
}

// colorsOf are a team's colours as a game's scoreboard gives them; [] for a
// game it does not play
func colorsOf(g season.Game, teamID string) []string {
	switch teamID {
	case g.Home.Team.ID:
		return orEmpty(g.Home.Colors)
	case g.Away.Team.ID:
		return orEmpty(g.Away.Colors)
	}
	return []string{}
}
