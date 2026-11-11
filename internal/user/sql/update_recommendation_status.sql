UPDATE recommendation
SET status = $2
WHERE id = $1
RETURNING id, user_id, movie_id, status, created_at, updated_at
