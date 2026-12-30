package search

// Names people type that ESPN's own does not sound like, by its ID
var teamAliases = map[string]string{
	"93":    "Атлетик Бильбао",
	"122":   "Кёльн",
	"125":   "Айнтрахт",
	"127":   "Гамбург",
	"132":   "Бавария",
	"134":   "Штутгарт",
	"142":   "Фейеноорд",
	"160":   "ПСЖ Пари Сен-Жермен Париж PSG",
	"170":   "Труа",
	"172":   "Осер",
	"268":   "Боруссия Гладбах Менхенгладбах",
	"360":   "МЮ",
	"361":   "Ньюкасл",
	"362":   "Астон Вилла",
	"375":   "Лестер",
	"376":   "Саутгемптон",
	"382":   "МС",
	"2697":  "Ле Ман",
	"2922":  "Хетафе",
	"2980":  "Будё-Глимт",
	"3236":  "Гавр",
	"6851":  "Париж",
	"10388": "Эльферсберг",
}

// The leagues are named in Russian here, so these are the other way round
var leagueAliases = map[string]string{
	"eng.1":               "Premier League EPL АПЛ Англия",
	"esp.1":               "La Liga LaLiga Примера Испания",
	"ita.1":               "Serie A Италия",
	"ger.1":               "Bundesliga Германия",
	"fra.1":               "Ligue 1 Франция",
	"uefa.champions":      "Champions League UCL ЛЧ",
	"uefa.europa":         "Europa League UEL ЛЕ",
	"uefa.europa.conf":    "Conference League UECL ЛК",
	"uefa.super_cup":      "UEFA Super Cup",
	"eng.fa":              "FA Cup",
	"eng.league_cup":      "Carabao Cup EFL Cup",
	"ger.dfb_pokal":       "DFB Pokal",
	"esp.copa_del_rey":    "Copa del Rey",
	"ita.coppa_italia":    "Coppa Italia",
	"fra.coupe_de_france": "Coupe de France",
}
