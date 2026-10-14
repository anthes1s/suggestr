DELETE FROM user_movie
WHERE user_id = $1 AND movie_id = $2
RETURNING movie_id
