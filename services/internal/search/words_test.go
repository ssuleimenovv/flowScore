package search

import "testing"

// People type the names in Russian the way they sound
func TestRussian(t *testing.T) {
	for query, name := range map[string]string{
		"челси": "Chelsea", "реал мадрид": "Real Madrid", "ман сити": "Manchester City", "ливерпуль": "Liverpool",
		"вест хэм": "West Ham United", "брайтон": "Brighton & Hove Albion", "вулверхэмптон": "Wolverhampton Wanderers",
		"ювентус": "Juventus", "болонья": "Bologna", "дженоа": "Genoa", "лечче": "Lecce", "кальяри": "Cagliari",
		"вильярреал": "Villarreal", "севилья": "Sevilla", "сельта": "Celta Vigo", "жирона": "Girona",
		"боруссия дортмунд": "Borussia Dortmund", "вольфсбург": "VfL Wolfsburg", "лейпциг": "RB Leipzig", "шальке": "Schalke 04",
		"лион": "Lyon", "лилль": "Lille", "ницца": "Nice", "анже": "Angers", "марсель": "Marseille",
		"холанд": "Erling Haaland", "мбаппе": "Kylian Mbappé", "беллингем": "Jude Bellingham", "джуд": "Jude Bellingham",
		"винисиус": "Vinícius Júnior", "левандовски": "Robert Lewandowski", "модрич": "Luka Modric", "салах": "Mohamed Salah",
		"эдегор": "Martin Ødegaard", "хаверц": "Kai Havertz", "ямаль": "Lamine Yamal", "кейн": "Harry Kane",
	} {
		if fitAll(wordsOf(query), wordsOf(name)) == none {
			t.Errorf("%q does not find %q", query, name)
		}
	}
}

func TestFit(t *testing.T) {
	for _, c := range []struct {
		query, name string
		want        int
	}{
		{"chelsea", "Chelsea", exact},
		{"chel", "Chelsea", prefix},
		{"City man", "Manchester City", prefix}, // in any order
		{"odegaard", "Martin Ødegaard", exact},
		{"mbappe", "Kylian Mbappé", exact},
		{"halland", "Erling Haaland", sounds}, // a slip in the double letter
		{"sea", "Chelsea", none},              // from the beginning of a word only
		{"real", "Royal Antwerp", none},
		{"челси", "Celta Vigo", none},
		{"арсенал", "Chelsea", none},
		{"ямаль", "Malo Gusto", none},
		{"кайрат", "Thibaut Courtois", none},
		{"холан", "Erling Haaland", bones}, // not typed to the end yet
		{"chelsea arsenal", "Chelsea", none},
	} {
		if got := fitAll(wordsOf(c.query), wordsOf(c.name)); got != c.want {
			t.Errorf("%q for %q: %d, want %d", c.query, c.name, got, c.want)
		}
	}
}
