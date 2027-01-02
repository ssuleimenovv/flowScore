package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNoSession: signed out, expired, or never was
var ErrNoSession = errors.New("no such session")

// Sessions keeps where the users are signed in.
type Sessions struct {
	Pool *pgxpool.Pool
}

// Start signs a device in for ttl. hash is the refresh token's.
func (s *Sessions) Start(ctx context.Context, userID, hash string, ttl time.Duration) error {
	_, err := s.Pool.Exec(ctx, `
		INSERT INTO sessions (token_hash, user_id, expires_at)
		VALUES ($1, $2, now() + make_interval(secs => $3))`, hash, userID, ttl.Seconds())
	return err
}

// Extend tells whose session it is and counts ttl anew, so whoever keeps
// coming back stays signed in. One query: nothing slips in between the
// check and the update.
func (s *Sessions) Extend(ctx context.Context, hash string, ttl time.Duration) (string, error) {
	var userID string
	err := s.Pool.QueryRow(ctx, `
		UPDATE sessions SET expires_at = now() + make_interval(secs => $2)
		WHERE token_hash = $1 AND expires_at > now()
		RETURNING user_id::text`, hash, ttl.Seconds()).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNoSession
	}
	return userID, err
}

// End signs one device out. A session already gone is fine.
func (s *Sessions) End(ctx context.Context, hash string) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, hash)
	return err
}

// EndAll signs the user out everywhere: after a new password.
func (s *Sessions) EndAll(ctx context.Context, userID string) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID)
	return err
}

// EndOthers signs the user out everywhere but the device of this session. A
// session already gone signs no one out.
func (s *Sessions) EndOthers(ctx context.Context, hash string) error {
	_, err := s.Pool.Exec(ctx, `
		DELETE FROM sessions WHERE token_hash <> $1 AND user_id = (
			SELECT user_id FROM sessions WHERE token_hash = $1 AND expires_at > now())`, hash)
	return err
}

// Count is on how many devices the user is signed in.
func (s *Sessions) Count(ctx context.Context, userID string) (int, error) {
	var n int
	err := s.Pool.QueryRow(ctx, `
		SELECT count(*) FROM sessions WHERE user_id = $1 AND expires_at > now()`, userID).Scan(&n)
	return n, err
}
