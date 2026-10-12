-- $1 TMDB ID
-- $2 IMDB ID
-- $3 Raw Json Message

INSERT INTO movie_raw (tmdb_id, imdb_id, raw) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;
