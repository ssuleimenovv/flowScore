package db

import (
	"context"
	"os"
	"slices"
	"testing"
)

func TestFollows(t *testing.T) {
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
	// The follows go with their users
	t.Cleanup(func() { pool.Exec(ctx, `DELETE FROM users WHERE email LIKE 'follows-%@flowscore.dev'`) })

	users := Users{Pool: pool}
	me, err := users.Create(ctx, "follows-me@flowscore.dev", "Тест", "hash")
	if err != nil {
		t.Fatal(err)
	}
	other, err := users.Create(ctx, "follows-other@flowscore.dev", "Другой", "hash")
	if err != nil {
		t.Fatal(err)
	}

	f := Follows{Pool: pool}
	want := func(userID string, want ...Follow) {
		t.Helper()
		got, err := f.List(ctx, userID)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("list: %v, %v, want %v", got, err, want)
		}
	}
	// The same ID as a team and as a player are two different things
	city, haaland, player382 := Follow{FollowTeam, "382"}, Follow{FollowPlayer, "253989"}, Follow{FollowPlayer, "382"}
	want(me.ID)
	for _, x := range []Follow{city, haaland, player382, city} {
		if err := f.Add(ctx, me.ID, x); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.Add(ctx, other.ID, city); err != nil {
		t.Fatal(err)
	}
	// The latest first; following again changes nothing
	want(me.ID, player382, haaland, city)

	// Removing is only the user's own, and twice is fine
	for range 2 {
		if err := f.Remove(ctx, me.ID, city); err != nil {
			t.Fatal(err)
		}
	}
	want(me.ID, player382, haaland)
	want(other.ID, city)

	if err := f.Add(ctx, me.ID, Follow{"league", "eng.1"}); err == nil {
		t.Error("followed a league: the table takes teams and players only")
	}
}
