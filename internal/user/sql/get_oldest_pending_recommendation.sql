SELECT
  r.id,
  r.user_id,
  r.movie_id,
  to_jsonb(m) AS movie,
  r.status,
  r.created_at,
  r.updated_at
FROM recommendation r
JOIN movie m ON m.id = r.movie_id
WHERE r.user_id = $1 AND r.status = 'pending'
ORDER BY r.created_at ASC
LIMIT 1;
