package db

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ssuleimenovv/flowscore/services/internal/live"
)

// Matches keeps the finished matches in Postgres, each as its last snapshot.
type Matches struct {
	Pool *pgxpool.Pool
}

// Save keeps the match. A match saved again replaces what was there.
func (m *Matches) Save(ctx context.Context, s live.Snapshot) error {
	body, err := json.Marshal(s)
	if err != nil {
		return err
	}
	_, err = m.Pool.Exec(ctx, `
		INSERT INTO matches (id, source, competition, kickoff_at, snapshot)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET snapshot = EXCLUDED.snapshot, finished_at = now()`,
		s.Match.ID, s.Match.Source, s.Match.CompetitionID, s.Match.KickoffAt, body)
	return err
}

// Get is live.Archive: the saved match, or false. A database that does not
// answer in time counts as not having it, so a viewer gets a 404, not a hang.
func (m *Matches) Get(matchID string) (live.Snapshot, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var body []byte
	err := m.Pool.QueryRow(ctx, `SELECT snapshot FROM matches WHERE id = $1`, matchID).Scan(&body)
	if errors.Is(err, pgx.ErrNoRows) {
		return live.Snapshot{}, false
	}
	if err != nil {
		log.Printf("db: match %s: %v", matchID, err)
		return live.Snapshot{}, false
	}
	var s live.Snapshot
	if err := json.Unmarshal(body, &s); err != nil {
		log.Printf("db: match %s: %v", matchID, err)
		return live.Snapshot{}, false
	}
	return s, true
}

// Followed is the finished matches of the teams the user follows that kicked
// off after since, the latest first. A match of two followed teams is there
// once.
func (m *Matches) Followed(ctx context.Context, userID string, since time.Time) ([]live.Snapshot, error) {
	rows, _ := m.Pool.Query(ctx, `
		SELECT snapshot FROM matches
		WHERE source = 'espn' AND kickoff_at > $2 AND EXISTS (
			SELECT FROM follows
			WHERE user_id = $1 AND kind = 'team'
			AND target_id IN (snapshot->'Match'->'Home'->>'ID', snapshot->'Match'->'Away'->>'ID'))
		ORDER BY kickoff_at DESC LIMIT 50`, userID, since)
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (live.Snapshot, error) {
		var s live.Snapshot
		err := row.Scan(&s) // pgx decodes a jsonb into a struct by itself
		return s, err
	})
}
