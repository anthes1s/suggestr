-- +goose Up

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION create_movie()
RETURNS TRIGGER AS $$
DECLARE
  v_movie_id UUID;
  v_inserted BOOLEAN;
  v_genres   JSONB := COALESCE(NEW.raw->'genres', '[]'::jsonb);
BEGIN
  INSERT INTO genre (tmdb_id, name)
  SELECT g->>'id', g->>'name'
  FROM jsonb_array_elements(v_genres) AS g
  ON CONFLICT (tmdb_id) DO UPDATE
    SET name = EXCLUDED.name
    WHERE genre.name IS DISTINCT FROM EXCLUDED.name;
 
  INSERT INTO movie (tmdb_id, imdb_id, name, overview, rating)
  VALUES (NEW.tmdb_id, NEW.imdb_id, NEW.raw->>'title', NEW.raw->>'overview', (NEW.raw->>'vote_average')::numeric)
  ON CONFLICT (tmdb_id) DO UPDATE
    SET imdb_id  = EXCLUDED.imdb_id,
        name     = EXCLUDED.name,
        overview = EXCLUDED.overview,
        rating   = EXCLUDED.rating
  RETURNING id, (xmax = 0) INTO v_movie_id, v_inserted;
 
  DELETE FROM junction_movie_to_genre j
  USING genre ge
  WHERE j.genre_id = ge.id
    AND j.movie_id = v_movie_id
    AND ge.tmdb_id NOT IN (
      SELECT g->>'id' FROM jsonb_array_elements(v_genres) AS g
    );
 
  INSERT INTO junction_movie_to_genre (movie_id, genre_id)
  SELECT v_movie_id, ge.id
  FROM jsonb_array_elements(v_genres) AS g
  JOIN genre ge ON ge.tmdb_id = g->>'id'
  ON CONFLICT (movie_id, genre_id) DO NOTHING;
 
  IF v_inserted THEN
    INSERT INTO outbox (id, aggregatetype, aggregateid, type, payload)
    SELECT
      m.id,
      'movie',
      m.id::text,
      'movie.created',
      to_jsonb(m) || jsonb_build_object(
        'genres',
        COALESCE(
          (SELECT jsonb_agg(
                    jsonb_build_object('id', ge.id, 'tmdb_id', ge.tmdb_id, 'name', ge.name)
                    ORDER BY ge.name
                  )
           FROM junction_movie_to_genre j
           JOIN genre ge ON ge.id = j.genre_id
           WHERE j.movie_id = m.id),
          '[]'::jsonb
        )
      )
    FROM movie m
    WHERE m.id = v_movie_id;
  END IF;
 
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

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

CREATE TRIGGER trigger_create_movie
AFTER INSERT OR UPDATE OF raw ON movie_raw
FOR EACH ROW EXECUTE FUNCTION create_movie();

-- +goose Down
DROP TRIGGER IF EXISTS trigger_create_movie ON movie_raw;

DROP TABLE IF EXISTS user_movie CASCADE;
DROP TABLE IF EXISTS junction_movie_to_genre CASCADE;
DROP TABLE IF EXISTS movie CASCADE;
DROP TABLE IF EXISTS genre CASCADE;
DROP TABLE IF EXISTS movie_raw CASCADE;

DROP FUNCTION IF EXISTS create_movie();

DROP TYPE IF EXISTS WATCH_STATUS;
