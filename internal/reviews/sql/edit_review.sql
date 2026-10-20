UPDATE review
SET
  text = $3,
  rating = $4
WHERE user_id = $1 AND movie_id = $2
RETURNING id, user_id, movie_id, text, rating, created_at, updated_at
