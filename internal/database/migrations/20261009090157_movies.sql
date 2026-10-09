-- +goose Up
CREATE TABLE movie_raw (
  internal_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

  imdb_id VARCHAR(256),
  data JSONB,

  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TRIGGER trigger_update_movie_raw_updated_at
BEFORE UPDATE ON movie_raw
FOR EACH ROW
EXECUTE FUNCTION updated_at();

-- +goose Down
DROP TABLE movie_raw CASCADE;
