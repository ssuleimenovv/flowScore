// Package youtube reads the newest videos of a club's channel from the
// YouTube Data API. A key is free and has 10 000 units a day; one channel
// costs 2, while a search would cost 100.
package youtube

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Video is one video of a channel, with what its card shows
type Video struct {
	ID          string
	Title       string
	Channel     string // "Man City"
	PublishedAt time.Time
	Length      time.Duration
	Image       string // the widest 16:9 picture it has
}

// Client asks the API. URL is empty for YouTube's own; a test server in tests
type Client struct {
	Key string
	URL string
}

var client = &http.Client{Timeout: 10 * time.Second}

// The most the API gives at once. Clubs post many Shorts, and they are left
// out, so a handful of videos needs a long look back
const page = 50

// A Short lasts up to three minutes; the API does not tell them apart
const shortest = 3 * time.Minute

// Latest is the newest videos of a channel that can play on our page, at
// most n: no Shorts, no streams still to come, none closed to other sites.
func (c Client) Latest(ctx context.Context, channel string, n int) ([]Video, error) {
	var uploads struct {
		Items []struct {
			ContentDetails struct{ VideoID string }
		}
	}
	// A channel's uploads are a playlist whose ID is the channel's with UU for UC
	err := c.get(ctx, "/playlistItems", url.Values{
		"part":       {"contentDetails"},
		"playlistId": {"UU" + strings.TrimPrefix(channel, "UC")},
		"maxResults": {strconv.Itoa(page)},
	}, &uploads)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(uploads.Items))
	for _, it := range uploads.Items {
		ids = append(ids, it.ContentDetails.VideoID)
	}
	if len(ids) == 0 {
		return nil, nil
	}

	var found struct {
		Items []struct {
			ID      string
			Snippet struct {
				Title                string
				ChannelTitle         string
				PublishedAt          time.Time
				LiveBroadcastContent string // "none" for a plain video
				Thumbnails           map[string]struct{ URL string }
			}
			ContentDetails struct{ Duration string }
			Status         struct{ Embeddable bool }
		}
	}
	err = c.get(ctx, "/videos", url.Values{
		"part": {"snippet,contentDetails,status"},
		"id":   {strings.Join(ids, ",")},
	}, &found)
	if err != nil {
		return nil, err
	}
	var videos []Video
	for _, it := range found.Items {
		s := it.Snippet
		length := parseLength(it.ContentDetails.Duration)
		if !it.Status.Embeddable || s.LiveBroadcastContent != "none" || length <= shortest {
			continue
		}
		videos = append(videos, Video{
			ID: it.ID, Title: s.Title, Channel: s.ChannelTitle, PublishedAt: s.PublishedAt, Length: length,
			// "high" and "standard" are 4:3 with black bars
			Image: cmp.Or(s.Thumbnails["maxres"].URL, s.Thumbnails["medium"].URL),
		})
	}
	// The API does not promise to keep the order it was asked in
	slices.SortStableFunc(videos, func(a, b Video) int { return b.PublishedAt.Compare(a.PublishedAt) })
	return videos[:min(n, len(videos))], nil
}

func (c Client) get(ctx context.Context, path string, query url.Values, into any) error {
	base := cmp.Or(c.URL, "https://www.googleapis.com/youtube/v3")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path+"?"+query.Encode(), nil)
	if err != nil {
		return err
	}
	// In a header and not in the URL, which errors and logs repeat
	req.Header.Set("X-Goog-Api-Key", c.Key)
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		why, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return fmt.Errorf("youtube: %s: %s", res.Status, why)
	}
	return json.NewDecoder(res.Body).Decode(into)
}

var lengthParts = regexp.MustCompile(`^P(?:(\d+)D)?T?(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?$`)

// parseLength reads "PT1H2M3S"; 0 for anything else
func parseLength(s string) time.Duration {
	m := lengthParts.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	var d time.Duration
	for i, unit := range []time.Duration{24 * time.Hour, time.Hour, time.Minute, time.Second} {
		n, _ := strconv.Atoi(m[i+1]) // "" is 0
		d += time.Duration(n) * unit
	}
	return d
}
