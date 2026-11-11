SELECT
  m.id,
  m.tmdb_id,
  m.imdb_id,
  m.name,
  m.overview,
  m.poster,
  m.rating AS imdb_rating,
  (
    SELECT ROUND(AVG(r.rating), 1)
    FROM review r
    WHERE r.movie_id = m.id
  ) AS suggestr_rating,
  m.updated_at,
  m.created_at
FROM movie m
WHERE m.id = $1
