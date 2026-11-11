INSERT INTO recommendation (user_id, movie_id)
VALUES ($1, $2)
RETURNING id, user_id, movie_id, status, created_at, updated_at;
