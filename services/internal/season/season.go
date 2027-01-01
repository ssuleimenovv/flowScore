// Package season keeps what the current season of each league has come to:
// its table, all its matches by round, and the Flow of every match played,
// which it gets by running the match through the Flow engine once it is over.
package season

import (
	"context"
	"log"
	"slices"
	"sync"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/flow"
	"github.com/ssuleimenovv/flowscore/services/internal/provider/espn"
	"github.com/ssuleimenovv/flowscore/services/internal/xg"
)

// League is one league's season as far as it has been read.
type League struct {
	ID        string // "eng.1"
	Table     espn.Table
	Games     []Game             // the whole season, by kick-off
	Ratings   map[string]float64 // each team's strength for the outcome model, by team ID
	UpdatedAt time.Time
}

// Game is one match of the season.
type Game struct {
	espn.Game
	Round int        // 1 for the first round; worked out, ESPN does not say
	Flow  *MatchFlow // nil until the match is over and read
}

// Seasons reads the seasons of some leagues from ESPN and keeps them. Its
// methods are safe to call from many goroutines.
type Seasons struct {
	Client *espn.Client
	Params flow.Params
	XG     *xg.Model // nil leaves xG at 0

	mu      sync.RWMutex
	leagues map[string]League
	flows   map[string]MatchFlow // by match ID: a match over stays over
}

// League returns a league's season, and false before it has been read.
func (s *Seasons) League(id string) (League, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.leagues[id]
	return l, ok
}

// Run reads every league now and again every every, until ctx is done.
func (s *Seasons) Run(ctx context.Context, leagues []string, every time.Duration) {
	for {
		for _, id := range leagues {
			start := time.Now()
			if err := s.Refresh(ctx, id); err != nil {
				log.Printf("season %s: %v", id, err)
			} else {
				log.Printf("season %s: read in %s", id, time.Since(start).Round(time.Second))
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
	}
}

// Refresh reads a league again: its table, every day of its calendar (a
// cup's whole season, a year at a time) and the matches over since the
// last time. A match that cannot be read is
// left for the next time.

func (s *Seasons) Refresh(ctx context.Context, id string) error {
	table, err := s.Client.Standings(ctx, id)
	if err != nil {
		return err
	}
	today, err := s.Client.Board(ctx, id, time.Time{})
	if err != nil {
		return err
	}

	// A cup's table may be on the next season while its matches are still the
	// last one's, as the Coupe de France's is before its draw: the season is
	// the one the matches are of
	if today.SeasonYear > 0 {
		table.Season = today.SeasonYear
	}

	seen := map[string]bool{}
	var games []Game
	add := func(b espn.Board) {
		for _, g := range b.Games {
			// A day of ESPN's runs into the next one: a late match is on both
			if !seen[g.ID] {
				seen[g.ID] = true
				games = append(games, Game{Game: g})
			}
		}
	}
	if len(today.Days) > 0 {
		for _, day := range today.Days {
			b, err := s.Client.Board(ctx, id, day)
			if err != nil {
				return err
			}
			add(b)
		}
	} else if start := today.SeasonStart; !start.IsZero() {
		// A cup lists no days. The year its season starts in still has the
		// last season's knockouts, so whatever came before the start goes
		for y := start.Year(); y <= time.Now().Year(); y++ {
			b, err := s.Client.Year(ctx, id, y)
			if err != nil {
				return err
			}
			b.Games = slices.DeleteFunc(b.Games, func(g espn.Game) bool { return g.Start.Before(start) })
			add(b)
		}
	}

	for i := range games {
		g := &games[i]
		if g.State != "post" {
			continue
		}
		f, ok := s.flow(g.ID)
		if !ok {
			if f, err = s.read(ctx, id, g.ID); err != nil {
				log.Printf("season %s, match %s: %v", id, g.ID, err)
				continue
			}
			s.mu.Lock()
			s.flows[g.ID] = f
			s.mu.Unlock()
		}
		g.Flow = &f
	}
	slices.SortStableFunc(games, func(a, b Game) int { return a.Start.Compare(b.Start) })
	numberRounds(games)

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.leagues == nil {
		s.leagues = map[string]League{}
	}
	s.leagues[id] = League{ID: id, Table: table, Games: games, Ratings: ratings(games), UpdatedAt: time.Now().UTC()}
	return nil
}

// PlayedFlow is each team's Flow in a match over that the season has read,
// averaged over the match; false for any other match, a cup's for one.
func (s *Seasons) PlayedFlow(matchID string) (home, away float64, ok bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f, ok := s.flows[matchID]
	return f.Home, f.Away, ok
}

func (s *Seasons) flow(matchID string) (MatchFlow, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.flows == nil {
		s.flows = map[string]MatchFlow{}
	}
	f, ok := s.flows[matchID]
	return f, ok
}

// read reads a finished match: runs it through the engine, and works out
// from its lineups what each player did
func (s *Seasons) read(ctx context.Context, league, matchID string) (MatchFlow, error) {
	body, err := s.Client.Summary(ctx, league, matchID)
	if err != nil {
		return MatchFlow{}, err
	}
	_, events, err := espn.Played(body)
	if err != nil {
		return MatchFlow{}, err
	}
	f := Measure(events, s.Params, s.XG)
	// A match without the lineups still has its Flow
	if lineups, err := espn.ParseRosters(body); err == nil {
		f.Players = Players(events, lineups, s.XG, flow.Trace(events, s.Params))
	}
	return f, nil
}

// numberRounds gives each match its round: one more than the last round
// either team has played. A match put off to later gets a later round,
// which is where it is played. A knockout match has none: its stage tells
// where it is.
func numberRounds(games []Game) {
	last := map[string]int{} // by team ID
	for i := range games {
		g := &games[i]
		if Knockout(g.Stage) {
			continue
		}
		g.Round = max(last[g.Home.Team.ID], last[g.Away.Team.ID]) + 1
		last[g.Home.Team.ID], last[g.Away.Team.ID] = g.Round, g.Round

	}
}

// Stages are ESPN's knockout stages, in the order a cup plays them
var Stages = []string{
	"preliminary-round", "qualifying-round",
	"first-round", "second-round", "third-round", "fourth-round", "fifth-round",
	"round-of-64", "round-of-32", "knockout-round-playoffs", "round-of-16",
	"quarterfinals", "semifinals", "final",
}

// Knockout tells a knockout stage from a league's season or a cup's league phase
func Knockout(stage string) bool {
	return slices.Contains(Stages, stage)
}
