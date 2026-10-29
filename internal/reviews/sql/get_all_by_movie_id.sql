SELECT
  r.id,
  r.user_id,
  r.movie_id,
  users.name AS name,
  r.text,
  r.rating,
  r.created_at,
  r.updated_at
FROM review AS r
JOIN movie ON r.movie_id = movie.id
JOIN users ON r.user_id = users.id
WHERE movie_id = $1
ORDER BY created_at ASC;
