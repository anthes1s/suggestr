-- $1 = User ID
SELECT 
  user_movie.id AS id,
  user_movie.movie_id AS movie_id, 
  movie.name AS name,
  user_movie.status AS status,
  user_movie.watched_at AS watched_at,
  user_movie.created_at AS created_at
FROM user_movie 
JOIN movie ON user_movie.movie_id = movie.id
WHERE user_movie.user_id = $1
ORDER BY user_movie.created_at ASC
