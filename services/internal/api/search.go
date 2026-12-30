package api

import (
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/ssuleimenovv/flowscore/services/internal/live"
	"github.com/ssuleimenovv/flowscore/services/internal/photo"
	"github.com/ssuleimenovv/flowscore/services/internal/search"
	"github.com/ssuleimenovv/flowscore/services/internal/season"
)

// RegisterSearch adds the search route of api/openapi.yaml: it looks through
// the seasons the gateway follows
func RegisterSearch(mux *http.ServeMux, seasons Seasons, ids []string) {
	mux.HandleFunc("GET /api/v1/search", searchHandler(&searchIndex{seasons: seasons, ids: ids}))
}

// searchIndex keeps the names ready, and reads them again once a season has
// been read again
type searchIndex struct {
	seasons Seasons
	ids     []string

	mu    sync.Mutex
	made  []time.Time // when each season it was built from had been read
	index *search.Index
}

// get is the index of the seasons read so far; reading is true while some
// are not there yet
func (s *searchIndex) get() (index *search.Index, reading bool) {
	var leagues []season.League
	made := make([]time.Time, len(s.ids))
	for i, id := range s.ids {
		l, ok := s.seasons.League(id)
		if !ok {
			reading = true
			continue
		}
		leagues, made[i] = append(leagues, l), l.UpdatedAt
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.index == nil || !slices.EqualFunc(s.made, made, time.Time.Equal) {
		s.index, s.made = search.Build(leagues, nameOf), made
	}
	return s.index, reading
}

type searchTeam struct {
	Team   team        `json:"team"`
	Colors []string    `json:"colors"`
	League *teamLeague `json:"league"` // null for a club met in the cups alone
}

type searchPlayer struct {
	ID       string       `json:"id"`
	Name     string       `json:"name"`
	Number   string       `json:"number"`   // "" when ESPN gives none
	Position string       `json:"position"` // goalkeeper, defender, midfielder or forward; "" for a player who only comes on
	Club     searchTeam   `json:"club"`
	Photo    *photo.Photo `json:"photo"` // null when Commons has none
}

type searchLeague struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type searchMatch struct {
	ID        string      `json:"id"`
	LeagueID  string      `json:"leagueId"`
	League    string      `json:"league"`
	KickoffAt time.Time   `json:"kickoffAt"`
	State     string      `json:"state"` // pre, in or post
	Home      team        `json:"home"`
	Away      team        `json:"away"`
	Score     *live.Score `json:"score"` // null before kick-off
}

type searchResults struct {
	Teams   []searchTeam   `json:"teams"`
	Leagues []searchLeague `json:"leagues"`
	Players []searchPlayer `json:"players"` // by their own name
	Squad   []searchPlayer `json:"squad"`   // the first team's, whoever did most first
	Matches []searchMatch  `json:"matches"` // to come, the soonest first; then over, the newest first
}

// Longer than any name: whoever sends more is not looking for one
const maxQuery = 60

// searchHandler answers 422 for a query that cannot be a name, and 503 when
// nothing was found but a season is still being read: it may be in there
func searchHandler(names *searchIndex) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		if q == "" || !utf8.ValidString(q) || utf8.RuneCountInString(q) > maxQuery {
			writeProblem(w, http.StatusUnprocessableEntity, "Not a name to look for")
			return
		}
		index, reading := names.get()
		found := index.Find(q)
		if reading && len(found.Teams)+len(found.Leagues)+len(found.Players)+len(found.Matches) == 0 {
			w.Header().Set("Retry-After", "30")
			writeProblem(w, http.StatusServiceUnavailable, "The season is still being read")
			return
		}
		writeJSON(w, http.StatusOK, toResults(found))
	}
}

func toResults(found search.Results) searchResults {
	out := searchResults{
		Teams: []searchTeam{}, Leagues: []searchLeague{}, Matches: []searchMatch{},
		Players: toSearchPlayers(found.Players), Squad: toSearchPlayers(found.Squad),
	}
	for _, t := range found.Teams {
		out.Teams = append(out.Teams, toSearchTeam(t))
	}
	for _, l := range found.Leagues {
		out.Leagues = append(out.Leagues, searchLeague{ID: l.ID, Name: l.Name})
	}
	for _, m := range found.Matches {
		out.Matches = append(out.Matches, searchMatch{
			ID: m.ID, LeagueID: m.LeagueID, League: nameOf(m.LeagueID), KickoffAt: m.Start, State: m.State,
			Home: toTeam(m.Home.Team), Away: toTeam(m.Away.Team), Score: scoreOf(m.Game),
		})
	}
	return out
}

func toSearchPlayers(players []search.Player) []searchPlayer {
	out := make([]searchPlayer, 0, len(players))
	for _, p := range players {
		out = append(out, searchPlayer{
			ID: p.ID, Name: p.Name, Number: p.Number, Position: p.Role,
			Club: toSearchTeam(p.Team), Photo: photo.Of(p.ID),
		})
	}
	return out
}

func toSearchTeam(t search.Team) searchTeam {
	out := searchTeam{Team: toTeam(t.Team), Colors: orEmpty(t.Colors)}
	if t.LeagueID != "" {
		out.League = &teamLeague{ID: t.LeagueID, Name: nameOf(t.LeagueID), Rank: t.Rank}
	}
	return out
}
