package search

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// A word is one of a name's or of a query's, in three forms, from exact to
// loose. ESPN writes the names in Latin letters, and people type them in
// Russian the way they sound, so the loose forms are about the sound.
type word struct {
	plain    string // small, without accents: "chelsea", "челси"
	sound    string // as it sounds, more or less: "čelsea", "čelsi"
	bones    string // the sound without its vowels: "čls", "čls"
	cyrillic bool
}

// How well a query fits a name: the less, the better
const (
	exact  = iota // the whole word
	prefix        // its beginning
	sounds        // it sounds alike
	bones         // only the consonants agree
	none
)

// fit compares a word of a query with a word of a name
func (q word) fit(w word) int {
	switch {
	case q.plain == w.plain:
		return exact
	case strings.HasPrefix(w.plain, q.plain):
		return prefix
	case len(q.sound) > 2 && strings.HasPrefix(w.sound, q.sound):
		return sounds
	// Typed in Latin letters, a name is spelled as it is: "real" is no "Royal"
	case !q.cyrillic || w.cyrillic:
		return none
	// "Ямаль" is no "Malo", though the consonants are the same
	case startsOpen(q.sound) != startsOpen(w.sound):
		return none
	case len(q.bones) > 1 && q.bones == w.bones:
		return bones
	// Of a beginning the vowels count too: "Кайрат" is no "Courtois"
	case len(q.bones) > 2 && strings.HasPrefix(w.bones, q.bones) && slips(q.sound, w.sound) <= len(q.sound)/3:
		return bones
	}
	return none
}

// fitAll is how well a query fits a name: each of its words has to be in the
// name, in any order, and the worst of them counts
func fitAll(query, name []word) int {
	worst := exact
	for _, q := range query {
		best := none
		for _, w := range name {
			best = min(best, q.fit(w))
		}
		worst = max(worst, best)
	}
	return worst
}

// Letters that do not come apart into a plain one and an accent
var plainLetters = strings.NewReplacer(
	"ø", "o", "ł", "l", "đ", "d", "ð", "d", "ı", "i", "ß", "ss", "æ", "ae", "œ", "oe", "þ", "th", "ё", "е",
)

// wordsOf takes a name or a query apart
func wordsOf(name string) []word {
	lower := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	// "й" would come apart into "и" and an accent too: Russian stays as it is
	for _, r := range lower {
		if unicode.Is(unicode.Cyrillic, r) {
			b.WriteRune(r)
			continue
		}
		for _, d := range norm.NFD.String(string(r)) {
			if !unicode.Is(unicode.Mn, d) {
				b.WriteRune(d)
			}
		}
	}
	parts := strings.FieldsFunc(plainLetters.Replace(b.String()), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	words := make([]word, 0, len(parts))
	for _, p := range parts {
		w := word{plain: p, cyrillic: strings.ContainsFunc(p, func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) })}
		if w.cyrillic {
			w.sound = single(russian.Replace(p))
		} else {
			w.sound = single(latin(p))
		}
		w.bones = bonesOf(w.sound)
		words = append(words, w)
	}
	return words
}

// The Russian letters by sound. č and š are one letter each, so that "ч" is
// not taken for a "c".
var russian = strings.NewReplacer(
	"дж", "j", "кс", "x",
	"а", "a", "б", "b", "в", "v", "г", "g", "д", "d", "е", "e", "ж", "j", "з", "z", "и", "i", "й", "i",
	"к", "k", "л", "l", "м", "m", "н", "n", "о", "o", "п", "p", "р", "r", "с", "s", "т", "t", "у", "u",
	"ф", "f", "х", "h", "ц", "z", "ч", "č", "ш", "š", "щ", "š", "ъ", "", "ы", "i", "ь", "", "э", "e",
	"ю", "iu", "я", "ia",
)

// Latin letters by sound. The longer ones come first: a replacer takes the
// first that fits.
var latinSounds = strings.NewReplacer(
	"sch", "š", "tch", "č", "ch", "č", "sh", "š", "ght", "t", "ph", "f", "th", "t", "ck", "k", "tz", "z",
	"gli", "li", "gn", "n", "cce", "če", "cci", "či", "ce", "se", "ci", "si", "cy", "si", "ge", "je", "gi", "ji",
	"c", "k", "q", "k", "w", "v", "y", "i",
)

// The ending of "Modric": ESPN leaves out its accent
var slavic = regexp.MustCompile(`([^t]i)c$`)

func latin(w string) string {
	return latinSounds.Replace(slavic.ReplaceAllString(w, "${1}ch"))
}

// single keeps one of each letters in a row: "haaland" is "haland"
func single(s string) string {
	return string(slices.Compact([]rune(s)))
}

// slips is how many letters to change, add or drop to make of a the beginning
// of b it is closest to
func slips(a, b string) int {
	row := make([]int, len(b)+1) // for no letters of a yet
	for j := range row {
		row[j] = j
	}
	for i := range len(a) {
		before := row[0]
		row[0] = i + 1
		for j := range len(b) {
			change := before
			if a[i] != b[j] {
				change++
			}
			before = row[j+1]
			row[j+1] = min(change, row[j]+1, row[j+1]+1)
		}
	}
	return slices.Min(row)
}

// startsOpen tells a word that begins with a vowel; "j" is as good as one
func startsOpen(sound string) bool {
	return sound != "" && strings.ContainsRune(vowels, rune(sound[0]))
}

const vowels = "aeiouj"

// bonesOf leaves the consonants. An "h" inside a word is seldom heard, "j"
// is as good as a vowel ("Juventus", "Ювентус"), and z and s get mixed up.
func bonesOf(sound string) string {
	var b strings.Builder
	for i, r := range sound {
		switch {
		case strings.ContainsRune(vowels, r), r == 'h' && i > 0:
		case r == 'z', r == 'š':
			b.WriteRune('s')
		case r == 'x':
			b.WriteString("ks")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
