package db

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

func TestSessions(t *testing.T) {
	url := os.Getenv("FLOWSCORE_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("FLOWSCORE_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	// The sessions go with their user
	t.Cleanup(func() { pool.Exec(ctx, `DELETE FROM users WHERE email = 'sessions@flowscore.dev'`) })

	users := Users{Pool: pool}
	u, err := users.Create(ctx, "sessions@flowscore.dev", "Тест", "hash")
	if err != nil {
		t.Fatal(err)
	}

	s := Sessions{Pool: pool}
	start := func(hash string, ttl time.Duration) {
		t.Helper()
		if err := s.Start(ctx, u.ID, hash, ttl); err != nil {
			t.Fatal(err)
		}
	}
	gone := func(hash string) {
		t.Helper()
		if _, err := s.Extend(ctx, hash, time.Hour); !errors.Is(err, ErrNoSession) {
			t.Errorf("session %s: %v, want ErrNoSession", hash, err)
		}
	}
	start("test-phone", time.Hour)
	start("test-laptop", time.Hour)
	start("test-tablet", time.Hour)
	start("test-old", -time.Minute)

	if id, err := s.Extend(ctx, "test-phone", time.Hour); err != nil || id != u.ID {
		t.Errorf("extend: %q, %v, want %q", id, err, u.ID)
	}
	gone("test-old")
	gone("test-unknown")

	// Signing out on the phone leaves the laptop in
	if err := s.End(ctx, "test-phone"); err != nil {
		t.Fatal(err)
	}
	gone("test-phone")
	if _, err := s.Extend(ctx, "test-laptop", time.Hour); err != nil {
		t.Errorf("laptop: %v", err)
	}

	if err := s.EndAll(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	gone("test-laptop")
	gone("test-tablet")
}
