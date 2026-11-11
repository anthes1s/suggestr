-- +goose Up
CREATE TYPE RECOMMENDATION_STATUS AS ENUM('pending', 'accepted', 'rejected');

CREATE TABLE recommendation (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  movie_id UUID NOT NULL REFERENCES movie(id) ON DELETE CASCADE,

  status RECOMMENDATION_STATUS NOT NULL DEFAULT 'pending',

  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TRIGGER trigger_update_recommendation_updated_at
BEFORE UPDATE ON recommendation
FOR EACH ROW EXECUTE FUNCTION updated_at();

-- +goose Down
DROP TABLE IF EXISTS recommendation CASCADE;
DROP TRIGGER IF EXISTS trigger_update_recommendation_updated_at ON recommendation;
