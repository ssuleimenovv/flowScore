-- When the password was last changed; NULL means it is still the first one
ALTER TABLE users ADD COLUMN password_changed_at timestamptz;
