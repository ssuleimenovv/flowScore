-- The teams and players a user follows, by their ESPN IDs. Names are not
-- kept: they come from the season, so they never go stale here
CREATE TABLE follows (
	user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	kind       text NOT NULL CHECK (kind IN ('team', 'player')),
	target_id  text NOT NULL,
	created_at timestamptz NOT NULL DEFAULT now(),
	PRIMARY KEY (user_id, kind, target_id)
);