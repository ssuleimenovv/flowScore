package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PushSubscription is a browser that gets push notifications, and what to
// send it.
type PushSubscription struct {
	Endpoint string // where the browser's maker takes the messages
	P256dh   string // the keys a message is encrypted with for this browser
	Auth     string

	Jumps     bool
	Goals     bool
	Matches   bool
	Threshold int // how much Flow has to rise in ten minutes to be a jump
}

// Push keeps the browsers that get push notifications.
type Push struct {
	Pool *pgxpool.Pool
}

// Save keeps the user's browser. One saved again takes the new settings, and
// the new owner: the one before signed out of it.
func (p *Push) Save(ctx context.Context, userID string, s PushSubscription) error {
	_, err := p.Pool.Exec(ctx, `
		INSERT INTO push_subscriptions (endpoint, user_id, p256dh, auth, jumps, goals, matches, threshold)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (endpoint) DO UPDATE SET
			user_id = EXCLUDED.user_id, p256dh = EXCLUDED.p256dh, auth = EXCLUDED.auth,
			jumps = EXCLUDED.jumps, goals = EXCLUDED.goals, matches = EXCLUDED.matches,
			threshold = EXCLUDED.threshold`,
		s.Endpoint, userID, s.P256dh, s.Auth, s.Jumps, s.Goals, s.Matches, s.Threshold)
	return err
}

// Remove forgets the user's browser. Another user's stays.
func (p *Push) Remove(ctx context.Context, userID, endpoint string) error {
	_, err := p.Pool.Exec(ctx, `
		DELETE FROM push_subscriptions WHERE endpoint = $1 AND user_id = $2`, endpoint, userID)
	return err
}

// Forget drops a browser whose push service no longer takes messages for it.
func (p *Push) Forget(ctx context.Context, endpoint string) error {
	_, err := p.Pool.Exec(ctx, `DELETE FROM push_subscriptions WHERE endpoint = $1`, endpoint)
	return err
}

// Following is the browsers of everyone who follows any of the teams. A
// browser is there once, whichever of them its user follows.
func (p *Push) Following(ctx context.Context, teamIDs ...string) ([]PushSubscription, error) {
	rows, _ := p.Pool.Query(ctx, `
		SELECT endpoint, p256dh, auth, jumps, goals, matches, threshold
		FROM push_subscriptions s
		WHERE EXISTS (
			SELECT FROM follows f
			WHERE f.user_id = s.user_id AND f.kind = 'team' AND f.target_id = ANY($1))`, teamIDs)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[PushSubscription])
}
