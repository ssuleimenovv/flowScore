package push

import (
	"fmt"

	"github.com/ssuleimenovv/flowscore/services/internal/event"
	"github.com/ssuleimenovv/flowscore/services/internal/live"
)

// message is what the service worker gets and shows
type message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"` // the page a tap opens
	// A message with the tag of one on the screen takes its place
	Tag string `json:"tag"`
}

// messageOf words the notice as the notifications page does
func messageOf(n live.Notice) message {
	m := n.Match
	names := m.Home.Name + " — " + m.Away.Name
	score := fmt.Sprintf("%s %d:%d %s", m.Home.Name, n.Score.Home, n.Score.Away, m.Away.Name)
	minute := fmt.Sprintf("%d′", n.Minute)
	if n.Added > 0 {
		minute = fmt.Sprintf("%d+%d′", n.Minute, n.Added)
	}

	out := message{
		URL: "/matches/" + m.ID,
		Tag: fmt.Sprintf("%s:%s:%s:%d:%d", m.ID, n.Kind, n.Side, n.Minute, n.Added),
	}
	switch n.Kind {
	case "goal":
		out.Title = "Гол " + teamOf(n).Name
		out.Body = score + " · " + minute
	case "red":
		out.Title = "Красная карточка " + teamOf(n).Name
		out.Body = names + " · " + minute
	case "jump":
		out.Title = "Скачок Flow: " + teamOf(n).Name
		out.Body = fmt.Sprintf("%.0f → %.0f за 10 минут · %s · %s", n.From, n.To, names, minute)
	case "end":
		out.Title = "Матч окончен"
		out.Body = score
	default:
		out.Title = "Матч начался"
		out.Body = names
	}
	if n.Player != "" {
		out.Body = n.Player + " · " + out.Body
	}
	return out
}

func teamOf(n live.Notice) event.Team {
	if n.Side == event.Away {
		return n.Match.Away
	}
	return n.Match.Home
}
