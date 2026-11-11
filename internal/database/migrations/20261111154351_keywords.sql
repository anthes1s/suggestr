-- +goose Up
CREATE TABLE keyword (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  movie_id UUID NOT NULL REFERENCES movie(id) ON DELETE CASCADE,

  text VARCHAR(256) NOT NULL,

  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW(),

  UNIQUE (movie_id, text)
);

CREATE TRIGGER trigger_update_keyword_updated_at
BEFORE UPDATE ON keyword
FOR EACH ROW EXECUTE FUNCTION updated_at();

-- +goose Down
DROP TABLE keyword CASCADE;
DROP TRIGGER IF EXISTS trigger_update_keyword_updated_at ON keyword;
