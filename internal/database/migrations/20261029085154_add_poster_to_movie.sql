-- +goose Up
ALTER TABLE movie ADD COLUMN poster VARCHAR(256);

-- +goose Down
ALTER TABLE movie DROP COLUMN poster;

DROP FUNCTION IF EXISTS create_movie();
