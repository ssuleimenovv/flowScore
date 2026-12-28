package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// What a user can follow
const (
	FollowTeam   = "team"
	FollowPlayer = "player"
)

// Follow is one team or player a user follows, by its ESPN ID.
type Follow struct {
	Kind string
	ID   string
}

// Follows keeps what the users follow.
type Follows struct {
	Pool *pgxpool.Pool
}

// Add follows a team or a player. Following it twice is fine.
func (f *Follows) Add(ctx context.Context, userID string, t Follow) error {
	_, err := f.Pool.Exec(ctx, `
		INSERT INTO follows (user_id, kind, target_id) VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING`, userID, t.Kind, t.ID)
	return err
}

// Remove stops following. What was not followed is fine too.
func (f *Follows) Remove(ctx context.Context, userID string, t Follow) error {
	_, err := f.Pool.Exec(ctx, `
		DELETE FROM follows WHERE user_id = $1 AND kind = $2 AND target_id = $3`, userID, t.Kind, t.ID)
	return err
}

// List is everything the user follows, the latest first.
func (f *Follows) List(ctx context.Context, userID string) ([]Follow, error) {
	// A failed query comes out of CollectRows as its error
	rows, _ := f.Pool.Query(ctx, `
		SELECT kind, target_id FROM follows WHERE user_id = $1
		ORDER BY created_at DESC, kind, target_id`, userID)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Follow])
}
