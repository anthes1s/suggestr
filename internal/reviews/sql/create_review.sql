INSERT INTO review (user_id, movie_id, text, rating)
VALUES ($1, $2, $3, $4)
returning id, user_id, movie_id, text, rating, created_at, updated_at
