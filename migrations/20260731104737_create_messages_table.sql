-- +goose Up
CREATE TABLE chatapp.messages (
	id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	content TEXT NOT NULL
		CONSTRAINT messages_content_length_check CHECK (char_length(content) <= 2000),
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE chatapp.messages;
