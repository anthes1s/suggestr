-- +goose Up
ALTER TABLE users ADD COLUMN IF NOT EXISTS avatar VARCHAR(256) NULL;

-- +goose Down
DROP TABLE users CASCADE;
