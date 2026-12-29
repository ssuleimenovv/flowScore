// Command photos finds the players' photos on Wikimedia Commons and writes
// internal/photo/photos.json, which the gateway carries. Run it from
// services/ after a transfer window, when the squads change:
//
//	go run ./cmd/photos
//
// ESPN gives the squads, Wikidata the person behind each player, Commons the
// picture with its author and licence.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/photo"
	"github.com/ssuleimenovv/flowscore/services/internal/provider/espn"
)

const leagues = "eng.1,esp.1,ger.1,ita.1,fra.1,uefa.champions,uefa.europa,uefa.europa.conf"

func main() {
	list := flag.String("espn", leagues, "ESPN leagues whose clubs' players to look for, comma-separated")
	out := flag.String("out", "internal/photo/photos.json", "where to write the photos")
	flag.Parse()
	start := time.Now()
	ctx := context.Background()

	players := squads(ctx, strings.Split(*list, ","))
	var ids, days []string
	for _, p := range players {
		ids = append(ids, p.ID)
		if p.Born != "" {
			days = append(days, p.Born)
		}
	}
	slices.Sort(days)
	days = slices.Compact(days)
	log.Printf("%d players, %d birthdays", len(players), len(days))

	known := slices.Concat(
		each(ids, 400, func(part []string) ([]person, error) { return byESPN(ctx, part) }),
		each(days, 100, func(part []string) ([]person, error) { return byBirthday(ctx, part) }),
	)
	people := map[string]person{}
	for _, w := range known {
		people[w.id] = w
	}
	all := slices.Collect(maps.Values(people))
	images := map[string]string{} // by player
	for _, p := range players {
		if w, ok := find(p, all); ok {
			images[p.ID] = w.image
		}
	}
	log.Printf("%d footballers with a photo, %d of them are our players", len(all), len(images))

	names := slices.Compact(slices.Sorted(maps.Values(images)))
	pictures := map[string]photo.Entry{}
	// One at a time: Commons counts the requests of a program without an account
	for part := range slices.Chunk(names, 50) {
		got, err := files(ctx, part)
		if err != nil {
			log.Fatal(err)
		}
		maps.Copy(pictures, got)
	}

	found := map[string]photo.Entry{}
	for _, p := range players {
		e, ok := pictures[images[p.ID]]
		if !ok || e.URL == "" || e.License == "" {
			continue
		}
		e.Name = p.Name
		found[p.ID] = e
	}
	if err := write(*out, found); err != nil {
		log.Fatal(err)
	}
	log.Printf("%d of %d players have a photo → %s in %v", len(found), len(players), *out, time.Since(start).Round(time.Second))
}

// squads are the players of every club in the leagues' tables, each once
func squads(ctx context.Context, leagues []string) []espn.Player {
	c := espn.NewClient()
	clubs := map[string]string{} // the league to ask for the club under
	for _, l := range leagues {
		t, err := c.Standings(ctx, l)
		if err != nil {
			log.Fatal(err)
		}
		for _, row := range t.Rows {
			if clubs[row.Team.ID] == "" {
				clubs[row.Team.ID] = l
			}
		}
	}
	squad := each(slices.Sorted(maps.Keys(clubs)), 1, func(part []string) ([]espn.Player, error) {
		return c.Squad(ctx, clubs[part[0]], part[0])
	})
	slices.SortFunc(squad, func(a, b espn.Player) int { return strings.Compare(a.ID, b.ID) })
	return slices.CompactFunc(squad, func(a, b espn.Player) bool { return a.ID == b.ID })
}

// each asks for the keys in parts, four at a time, and joins the answers.
// One failure stops the command: a file with a hole in it would take away
// photos the gateway already has.
func each[T any](keys []string, size int, ask func(part []string) ([]T, error)) []T {
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		all  []T
		free = make(chan struct{}, 4)
	)
	for part := range slices.Chunk(keys, size) {
		wg.Go(func() {
			free <- struct{}{}
			defer func() { <-free }()
			got, err := ask(part)
			if err != nil {
				log.Fatalf("%d keys from %s: %v", len(part), part[0], err)
			}
			mu.Lock()
			defer mu.Unlock()
			all = append(all, got...)
		})
	}
	wg.Wait()
	return all
}

// write keeps the players in order, so a new run shows only what changed
func write(path string, found map[string]photo.Entry) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	e := json.NewEncoder(f)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	return e.Encode(found) // a map's keys come out sorted
}
