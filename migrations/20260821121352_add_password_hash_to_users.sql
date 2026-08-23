-- +goose Up
ALTER TABLE chatapp.users 
ADD COLUMN password_hash TEXT NOT NULL
	CONSTRAINT users_password_hash_length_check 
	CHECK (char_length(password_hash) = 60);

-- +goose Down
ALTER TABLE chatapp.messages
DROP COLUMN password_hash;
