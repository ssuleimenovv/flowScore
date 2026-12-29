package api

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/youtube"
)

type clubVideos struct {
	channel string
	asked   int
	err     error
}

func (c *clubVideos) Latest(_ context.Context, channel string, _ int) ([]youtube.Video, error) {
	c.channel = channel
	c.asked++
	return []youtube.Video{{ID: "v1", Title: "Highlights", Length: 642 * time.Second}}, c.err
}

func TestVideos(t *testing.T) {
	tube := &clubVideos{}
	mux := http.NewServeMux()
	RegisterVideos(mux, tube)

	var list videoList
	getLeague(t, mux, "/api/v1/teams/382/videos", http.StatusOK, &list)
	if len(list.Items) != 1 || list.Items[0].ID != "v1" || list.Items[0].Seconds != 642 {
		t.Errorf("got %+v", list)
	}
	if tube.channel != youtube.ChannelOf("382") {
		t.Errorf("asked for channel %q", tube.channel)
	}

	// Kept: YouTube is asked once an hour, however many come
	getLeague(t, mux, "/api/v1/teams/382/videos", http.StatusOK, nil)
	// A club without a channel costs no request
	getLeague(t, mux, "/api/v1/teams/nobody/videos", http.StatusOK, &list)
	if len(list.Items) != 0 || tube.asked != 1 {
		t.Errorf("%d videos, YouTube asked %d times", len(list.Items), tube.asked)
	}
}

func TestVideosFail(t *testing.T) {
	mux := http.NewServeMux()
	RegisterVideos(mux, &clubVideos{err: errors.New("quotaExceeded")})
	getLeague(t, mux, "/api/v1/teams/382/videos", http.StatusBadGateway, nil)
}

func TestVideosWithoutKey(t *testing.T) {
	mux := http.NewServeMux()
	RegisterVideos(mux, nil)
	var list videoList
	getLeague(t, mux, "/api/v1/teams/382/videos", http.StatusOK, &list)
	if list.Items == nil || len(list.Items) != 0 {
		t.Errorf("got %+v, want an empty list", list)
	}
}
