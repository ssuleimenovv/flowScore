package main

import (
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/ssuleimenovv/flowscore/services/internal/provider/espn"
)

// person is a footballer of Wikidata who has a photo
type person struct {
	id    string // "Q28967995"
	espn  string // ESPN's ID of the player; "" when Wikidata has none
	born  string // "2000-07-21"
	names []string
	image string // the file's name on Commons
}

// find is the person a player is; false when there is none, or when two fit:
// no photo is better than somebody else's. ESPN's ID alone is not trusted,
// people type it into Wikidata by hand: the birthday or the name has to agree.
func find(p espn.Player, people []person) (person, bool) {
	var fits []person
	for _, w := range people {
		sameDay := p.Born != "" && w.born == p.Born
		if !sameDay && w.espn != p.ID {
			continue // before the names: they are slow to compare, and people are many
		}
		sameName := slices.ContainsFunc(w.names, func(n string) bool { return alike(p.Name, n) })
		if w.espn == p.ID && (sameDay || sameName) {
			return w, true
		}
		if sameDay && sameName {
			fits = append(fits, w)
		}
	}
	if len(fits) != 1 {
		return person{}, false
	}
	return fits[0], true
}

// alike tells whether two spellings name one player: the same words, or all
// the words of the shorter one in the longer ("Rúben Dias", "Rúben dos Santos
// Gato Alves Dias"). A single word has to be the whole name: too many players
// are a Gabriel.
func alike(a, b string) bool {
	short, long := words(a), words(b)
	if len(short) > len(long) {
		short, long = long, short
	}
	if len(short) == 0 || len(short) == 1 && len(long) > 1 {
		return false
	}
	for _, w := range short {
		if !slices.Contains(long, w) {
			return false
		}
	}
	return true
}

// Letters that do not come apart into a plain one and an accent
var plain = strings.NewReplacer("ø", "o", "ł", "l", "đ", "d", "ð", "d", "ı", "i", "ß", "ss", "æ", "ae", "œ", "oe", "þ", "th")

// words are a name's, small and without accents: "Ødegaard" is "odegaard"
func words(name string) []string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(name)) {
		if !unicode.Is(unicode.Mn, r) {
			b.WriteRune(r)
		}
	}
	return strings.FieldsFunc(plain.Replace(b.String()), func(r rune) bool { return !unicode.IsLetter(r) })
}
