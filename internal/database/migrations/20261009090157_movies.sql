-- +goose Up
CREATE TABLE movie_raw (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tmdb_id VARCHAR(256) UNIQUE NOT NULL,
  imdb_id VARCHAR(256) UNIQUE NOT NULL,
  raw JSONB NOT NULL,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE movie (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tmdb_id VARCHAR(256) UNIQUE NOT NULL,
  imdb_id VARCHAR(256) UNIQUE NOT NULL,

  name VARCHAR(256) NOT NULL,
  overview TEXT NULL,
  rating NUMERIC(3, 1) NULL,

  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE genre (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tmdb_id VARCHAR(256) UNIQUE NOT NULL,

  name VARCHAR(256) UNIQUE NOT NULL,

  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE junction_movie_to_genre (
  movie_id UUID,
  genre_id UUID,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW(),

  PRIMARY KEY (movie_id, genre_id),
  FOREIGN KEY (movie_id) REFERENCES movie(id) ON DELETE CASCADE,
  FOREIGN KEY (genre_id) REFERENCES genre(id) ON DELETE CASCADE
);

CREATE TYPE WATCH_STATUS AS ENUM('planned', 'watching', 'finished');

CREATE TABLE user_movie (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  movie_id UUID NOT NULL REFERENCES movie(id) ON DELETE CASCADE,
  status WATCH_STATUS DEFAULT 'planned',

  watched_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW(),

  UNIQUE(user_id, movie_id)
);

CREATE TRIGGER trigger_update_user_movie_updated_at
BEFORE UPDATE ON user_movie
FOR EACH ROW EXECUTE FUNCTION updated_at();

CREATE TRIGGER trigger_update_movie_raw_updated_at
BEFORE UPDATE ON movie_raw
FOR EACH ROW EXECUTE FUNCTION updated_at();

CREATE TRIGGER trigger_update_movie_updated_at
BEFORE UPDATE ON movie
FOR EACH ROW EXECUTE FUNCTION updated_at();

CREATE TRIGGER trigger_update_genre_updated_at
BEFORE UPDATE ON genre
FOR EACH ROW EXECUTE FUNCTION updated_at();

CREATE TRIGGER trigger_update_junction_movie_to_genre_updated_at
BEFORE UPDATE ON junction_movie_to_genre
FOR EACH ROW EXECUTE FUNCTION updated_at();

-- +goose Down
DROP TRIGGER IF EXISTS trigger_create_movie ON movie_raw;

DROP TABLE IF EXISTS user_movie CASCADE;
DROP TABLE IF EXISTS junction_movie_to_genre CASCADE;
DROP TABLE IF EXISTS movie CASCADE;
DROP TABLE IF EXISTS genre CASCADE;
DROP TABLE IF EXISTS movie_raw CASCADE;

DROP FUNCTION IF EXISTS create_movie();

DROP TYPE IF EXISTS WATCH_STATUS;
