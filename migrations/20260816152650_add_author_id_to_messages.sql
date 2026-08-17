-- +goose Up
ALTER TABLE chatapp.messages ADD COLUMN author_id UUID NOT NULL REFERENCES chatapp.users(id);

-- +goose Down
ALTER TABLE chatapp.messages DROP COLUMN author_id;
