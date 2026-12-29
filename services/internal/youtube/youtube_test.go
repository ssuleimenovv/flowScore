package youtube

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func video(id, day, duration, live string, embeddable bool) string {
	return fmt.Sprintf(`{"id":%q,
		"snippet":{"title":"T %s","channelTitle":"Man City","publishedAt":"2026-12-%sT10:00:00Z",
			"liveBroadcastContent":%q,"thumbnails":{"medium":{"url":"m.jpg"},"high":{"url":"h.jpg"}}},
		"contentDetails":{"duration":%q},"status":{"embeddable":%t}}`, id, id, day, live, duration, embeddable)
}

func TestLatest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Goog-Api-Key"); got != "k1" {
			t.Errorf("key %q", got)
		}
		switch r.URL.Path {
		case "/playlistItems":
			if got := r.FormValue("playlistId"); got != "UUabc" {
				t.Errorf("playlist %q", got)
			}
			fmt.Fprint(w, `{"items":[{"contentDetails":{"videoId":"a"}},{"contentDetails":{"videoId":"b"}}]}`)
		case "/videos":
			if got := r.FormValue("id"); got != "a,b" {
				t.Errorf("ids %q", got)
			}
			fmt.Fprintf(w, `{"items":[%s]}`, strings.Join([]string{
				video("short", "28", "PT58S", "none", true),
				video("closed", "28", "PT10M", "none", false),
				video("soon", "28", "P0D", "upcoming", true),
				video("third", "25", "PT5M", "none", true),
				video("second", "26", "PT1H2M3S", "none", true),
				video("first", "27", "PT10M42S", "none", true),
			}, ","))
		}
	}))
	t.Cleanup(srv.Close)

	got, err := Client{Key: "k1", URL: srv.URL}.Latest(context.Background(), "UCabc", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "first" || got[1].ID != "second" {
		t.Fatalf("got %+v", got)
	}
	if v := got[0]; v.Length != 10*time.Minute+42*time.Second || v.Channel != "Man City" || v.Image != "m.jpg" {
		t.Errorf("first is %+v", v)
	}
}

func TestLatestReportsRefusal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":{"message":"quotaExceeded"}}`, http.StatusForbidden)
	}))
	t.Cleanup(srv.Close)

	_, err := Client{Key: "k1", URL: srv.URL}.Latest(context.Background(), "UCabc", 4)
	if err == nil || !strings.Contains(err.Error(), "quotaExceeded") || strings.Contains(err.Error(), "k1") {
		t.Errorf("err = %v", err)
	}
}

func TestParseLength(t *testing.T) {
	for in, want := range map[string]time.Duration{
		"PT3M58S": 3*time.Minute + 58*time.Second,
		"PT2H":    2 * time.Hour,
		"P1DT1S":  24*time.Hour + time.Second,
		"P0D":     0,
		"soon":    0,
	} {
		if got := parseLength(in); got != want {
			t.Errorf("%s is %s, want %s", in, got, want)
		}
	}
}

// A slip in the file would show one club's videos on another's page
func TestChannels(t *testing.T) {
	if got := ChannelOf("382"); got != "UCkzCjdRMrW2vXLx8mvPVLdQ" {
		t.Errorf("Manchester City's is %q", got)
	}
	if got := ChannelOf("nobody"); got != "" {
		t.Errorf("a club without a channel has %q", got)
	}
	owner := map[string]string{}
	for team, ch := range channels {
		if !strings.HasPrefix(ch, "UC") || len(ch) != 24 {
			t.Errorf("team %s: %q is not a channel ID", team, ch)
		}
		if other, ok := owner[ch]; ok {
			t.Errorf("teams %s and %s share %s", team, other, ch)
		}
		owner[ch] = team
	}
}
