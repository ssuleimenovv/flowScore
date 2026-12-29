package photo

import (
	"strings"
	"testing"
)

func TestThumb(t *testing.T) {
	const at = "https://thumb.wikimedia.org/wikipedia/commons/thumb/a/ab/A.jpg/"
	if got := thumb(at + "500px-A.jpg"); got != at+"250px-A.jpg" {
		t.Errorf("thumb %s", got)
	}
	const whole = "https://upload.wikimedia.org/wikipedia/commons/a/ab/A.jpg"
	if got := thumb(whole); got != whole {
		t.Errorf("a small picture became %s", got)
	}
}

// The licences ask for the credit, so no photo may be without it
func TestPhotosCanBeCredited(t *testing.T) {
	if len(photos) == 0 {
		t.Fatal("photos.json is empty: run cmd/photos")
	}
	for id, p := range photos {
		if !strings.HasPrefix(p.URL, "https://") || p.License == "" || !strings.HasPrefix(p.Page, "https://commons.wikimedia.org/") {
			t.Errorf("player %s: %+v", id, *p)
		}
	}
	if Of("nobody") != nil {
		t.Error("a photo of nobody")
	}
}
