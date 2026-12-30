package api

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/event"
	"github.com/ssuleimenovv/flowscore/services/internal/season"
)

func searchFor(q string) string {
	return "/api/v1/search?q=" + url.QueryEscape(q)
}

func TestSearch(t *testing.T) {
	l := premierLeague()
	l.Games[0].Flow.Players = []season.PlayerMatch{{ID: "7", Name: "Bukayo Saka", Number: "7", Role: "forward", Side: event.Home}}
	mux := http.NewServeMux()
	RegisterSearch(mux, seasons{"eng.1": l}, []string{"eng.1"})

	var r searchResults
	getLeague(t, mux, searchFor("ars"), http.StatusOK, &r)
	if len(r.Teams) != 1 || r.Teams[0].Team.ID != "ARS" || r.Teams[0].League == nil || r.Teams[0].League.Name != "Премьер-лига" {
		t.Errorf("teams %+v", r.Teams)
	}
	if len(r.Squad) != 1 || r.Squad[0].Position != "forward" || r.Squad[0].Club.Team.ID != "ARS" {
		t.Errorf("squad %+v", r.Squad)
	}
	if len(r.Matches) != 3 || r.Matches[0].State != "pre" || r.Matches[0].Score != nil || r.Matches[1].Score == nil {
		t.Errorf("matches %+v", r.Matches)
	}

	getLeague(t, mux, searchFor("  "), http.StatusUnprocessableEntity, nil)
	getLeague(t, mux, searchFor(strings.Repeat("a", 61)), http.StatusUnprocessableEntity, nil)
}

func TestSearchWhileReading(t *testing.T) {
	read := seasons{"eng.1": premierLeague()}
	mux := http.NewServeMux()
	RegisterSearch(mux, read, []string{"eng.1", "esp.1"})
	// What is there is found; what is not may be in the other season
	getLeague(t, mux, searchFor("ars"), http.StatusOK, nil)
	getLeague(t, mux, searchFor("barcelona"), http.StatusServiceUnavailable, nil)

	// Read at last: the names are taken anew
	spain := premierLeague()
	spain.ID, spain.UpdatedAt = "esp.1", time.Now()
	spain.Table.Rows[0].Team = event.Team{ID: "83", Name: "Barcelona"}
	read["esp.1"] = spain
	var r searchResults
	getLeague(t, mux, searchFor("barcelona"), http.StatusOK, &r)
	if len(r.Teams) != 1 {
		t.Errorf("teams %+v", r.Teams)
	}
}
