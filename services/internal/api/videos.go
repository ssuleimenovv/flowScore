package api

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/youtube"
)

// Videos is where a club's videos come from: youtube.Client
type Videos interface {
	Latest(ctx context.Context, channel string, n int) ([]youtube.Video, error)
}

// The card has one large video and three small ones
const videosShown = 4

// An hour old is new enough, and the key's daily quota is not spent on visits
const videosFor = time.Hour

type video struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Channel     string    `json:"channel"`
	PublishedAt time.Time `json:"publishedAt"`
	Seconds     int       `json:"seconds"`
	Image       string    `json:"image"`
}

type videoList struct {
	TeamID string  `json:"teamId"`
	Items  []video `json:"items"`
}

// RegisterVideos adds a team's videos. Without videos, when no key is set,
// every team has an empty list, the same as a club without a channel.
func RegisterVideos(mux *http.ServeMux, videos Videos) {
	kept := newCache(videosFor, func(ctx context.Context, _, team string) ([]youtube.Video, error) {
		return videos.Latest(ctx, youtube.ChannelOf(team), videosShown)
	})
	mux.HandleFunc("GET /api/v1/teams/{teamId}/videos", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("teamId")
		list := videoList{TeamID: id, Items: []video{}}
		if videos == nil || youtube.ChannelOf(id) == "" {
			writeJSON(w, http.StatusOK, list)
			return
		}
		found, err := kept.get(r.Context(), "", id)
		if err != nil {
			log.Printf("videos of team %s: %v", id, err)
			writeProblem(w, http.StatusBadGateway, "YouTube did not give the videos")
			return
		}
		for _, v := range found {
			list.Items = append(list.Items, video{
				ID: v.ID, Title: v.Title, Channel: v.Channel, PublishedAt: v.PublishedAt,
				Seconds: int(v.Length.Seconds()), Image: v.Image,
			})
		}
		writeJSON(w, http.StatusOK, list)
	})
}
