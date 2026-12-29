package main

import (
	"testing"

	"github.com/ssuleimenovv/flowscore/services/internal/provider/espn"
)

func TestAlike(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"Martin Ødegaard", "Martin Odegaard", true},
		{"Rúben Dias", "Rúben dos Santos Gato Alves Dias", true},
		{"Son Heung-Min", "Heung-min Son", true},
		{"Rodri", "Rodri", true},
		{"Gabriel", "Gabriel Martinelli", false}, // one word names too many
		{"Lucas Hernández", "Theo Hernández", false},
		{"", "Rodri", false},
	} {
		if got := alike(c.a, c.b); got != c.want {
			t.Errorf("alike(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestFind(t *testing.T) {
	dias := espn.Player{ID: "233", Name: "Rúben Dias", Born: "1997-05-14"}
	right := person{id: "Q1", born: "1997-05-14", names: []string{"Rúben Dias"}, image: "right.jpg"}
	namesake := person{id: "Q2", born: "1990-01-01", names: []string{"Rúben Dias"}}
	sameDay := person{id: "Q3", born: "1997-05-14", names: []string{"Somebody Else"}}

	if got, ok := find(dias, []person{namesake, sameDay, right}); !ok || got.id != "Q1" {
		t.Errorf("by birthday and name: %+v, %v", got, ok)
	}
	if got, ok := find(dias, []person{namesake, sameDay}); ok {
		t.Errorf("took %+v, who is only a namesake or was born that day", got)
	}
	twin := right
	twin.id = "Q4"
	if got, ok := find(dias, []person{right, twin}); ok {
		t.Errorf("took %+v though two fit", got)
	}

	// ESPN's ID settles it, unless nothing else agrees: then it is a typo
	byID := twin
	byID.espn = "233"
	if got, ok := find(dias, []person{right, byID}); !ok || got.id != "Q4" {
		t.Errorf("by ESPN's ID: %+v, %v", got, ok)
	}
	typo := person{id: "Q5", espn: "233", born: "1988-02-02", names: []string{"Somebody Else"}}
	if got, ok := find(dias, []person{typo}); ok {
		t.Errorf("took %+v by a mistyped ID", got)
	}
}
