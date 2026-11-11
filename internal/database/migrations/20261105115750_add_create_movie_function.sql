-- +goose Up

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION create_movie()
RETURNS TRIGGER AS $$
DECLARE
  v_movie_id UUID;
  v_inserted BOOLEAN;
  v_genres   JSONB := COALESCE(NEW.raw->'genres', '[]'::jsonb);
  v_keywords JSONB := COALESCE(NEW.raw->'keywords'->'keywords', '[]'::jsonb);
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

  IF NEW.raw ? 'keywords' THEN
    DELETE FROM keyword
    WHERE movie_id = v_movie_id
      AND text NOT IN (
        SELECT k->>'name' FROM jsonb_array_elements(v_keywords) AS k
      );

    INSERT INTO keyword (movie_id, text)
    SELECT v_movie_id, k->>'name'
    FROM jsonb_array_elements(v_keywords) AS k
    ON CONFLICT (movie_id, text) DO NOTHING;
  END IF;

  -- movie.created is emitted only when the movie row was actually inserted;
  -- re-seeding / updating raw goes through DO UPDATE and emits nothing.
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
        ),
        'keywords',
        COALESCE(
          (SELECT jsonb_agg(
            jsonb_build_object(
              'id', kw.id, 'text', kw.text
             ) ORDER BY kw.text
            )
           FROM keyword kw
           WHERE kw.movie_id = m.id),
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

CREATE TRIGGER trigger_create_movie
AFTER INSERT OR UPDATE OF raw ON movie_raw
FOR EACH ROW EXECUTE FUNCTION create_movie();

-- +goose Down
DROP TRIGGER IF EXISTS trigger_create_movie ON movie_raw;

DROP FUNCTION IF EXISTS create_movie();
