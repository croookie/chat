-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE chatapp.users (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	username TEXT NOT NULL UNIQUE
		CONSTRAINT users_username_length_check CHECK (char_length(username) BETWEEN 3 AND 32),
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE chatapp.users;
DROP EXTENSION IF EXISTS pgcrypto;
