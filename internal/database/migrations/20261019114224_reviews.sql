-- +goose Up
CREATE TABLE review (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  movie_id UUID NOT NULL REFERENCES movie(id) ON DELETE CASCADE,
  text VARCHAR(5000) NOT NULL,
  rating SMALLINT CHECK (rating BETWEEN 1 AND 10),
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW(),

  UNIQUE (user_id, movie_id)
);

CREATE TRIGGER trigger_update_review_updated_at
BEFORE UPDATE ON review
FOR EACH ROW EXECUTE FUNCTION updated_at();

-- +goose Down
DROP TRIGGER IF EXISTS trigger_update_review_updated_at ON review;

DROP TABLE review CASCADE;
