-- +goose Up

ALTER TABLE users ADD COLUMN api_key VARCHAR(64);

UPDATE users
SET api_key = SHA2(RANDOM_BYTES(32), 256);

ALTER TABLE users
MODIFY COLUMN api_key VARCHAR(64) NOT NULL UNIQUE;


-- +goose Down

ALTER TABLE users DROP COLUMN api_key;