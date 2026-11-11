SELECT
  m.id, 
  m.tmdb_id, 
  m.imdb_id, 
  m.name, 
  m.overview, 
  m.poster,
  m.rating AS imdb_rating,
  (SELECT ROUND(AVG(r.rating), 1) FROM review r WHERE r.movie_id = m.id) AS suggestr_rating,
  COALESCE(
    (SELECT ARRAY_AGG(g.name ORDER BY g.name) 
     FROM junction_movie_to_genre j 
     JOIN genre g ON g.id = j.genre_id 
     WHERE j.movie_id = m.id), 
    '{}'
  ) AS genres,
  COALESCE(
    (SELECT ARRAY_AGG(k.text ORDER BY k.text) 
     FROM keyword k 
     WHERE k.movie_id = m.id), 
    '{}'
  ) AS keywords,
  m.updated_at,
  m.created_at
FROM movie m
WHERE m.id = $1;
