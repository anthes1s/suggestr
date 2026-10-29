-- +goose Up
ALTER TABLE movie ADD COLUMN poster VARCHAR(256);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION create_movie()
RETURNS TRIGGER AS $$
DECLARE
  v_movie_id UUID;
  v_genres   JSONB := COALESCE(NEW.raw->'genres', '[]'::jsonb);
BEGIN
  INSERT INTO genre (tmdb_id, name)
  SELECT g->>'id', g->>'name'
  FROM jsonb_array_elements(v_genres) AS g
  ON CONFLICT (tmdb_id) DO UPDATE
    SET name = EXCLUDED.name
    WHERE genre.name IS DISTINCT FROM EXCLUDED.name;

  INSERT INTO movie (tmdb_id, imdb_id, name, overview, rating, poster)
  VALUES (
    NEW.tmdb_id,
    NEW.imdb_id,
    NEW.raw->>'title',
    NEW.raw->>'overview',
    (NEW.raw->>'vote_average')::numeric,
    'https://image.tmdb.org/t/p/original' || (NEW.raw->>'poster_path')
  )
  ON CONFLICT (tmdb_id) DO UPDATE
    SET imdb_id  = EXCLUDED.imdb_id,
        name     = EXCLUDED.name,
        overview = EXCLUDED.overview,
        rating   = EXCLUDED.rating,
        poster   = EXCLUDED.poster
  RETURNING id INTO v_movie_id;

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

  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose Down
ALTER TABLE movie DROP COLUMN poster;

DROP FUNCTION IF EXISTS create_movie();
