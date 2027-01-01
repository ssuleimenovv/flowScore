-- The browsers that get push notifications. One browser is one endpoint,
-- and it belongs to whoever signed in there last. What to send is kept with
-- it, as the phone and the laptop may be set differently
CREATE TABLE push_subscriptions (
	endpoint   text PRIMARY KEY,
	user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	p256dh     text NOT NULL,
	auth       text NOT NULL,
	jumps      boolean NOT NULL,
	goals      boolean NOT NULL,
	matches    boolean NOT NULL,
	threshold  int NOT NULL,
	created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX push_subscriptions_by_user ON push_subscriptions (user_id);