SELECT
  m.id, m.tmdb_id, m.imdb_id, m.name, m.overview, m.poster,
  m.rating AS imdb_rating,
  (SELECT ROUND(AVG(r.rating), 1) FROM review r WHERE r.movie_id = m.id) AS suggestr_rating,
  COALESCE(ARRAY_AGG(g.name ORDER BY g.name) FILTER (WHERE g.id IS NOT NULL), '{}') AS genres,
  m.updated_at,
  m.created_at
FROM movie m
LEFT JOIN junction_movie_to_genre j ON j.movie_id = m.id
LEFT JOIN genre g ON g.id = j.genre_id
WHERE m.id = $1
GROUP BY m.id;
