-- $1 = User ID
SELECT
  user_movie.id         AS id,
  user_movie.movie_id   AS movie_id,
  movie.name            AS name,
  movie.poster          AS poster,
  user_movie.status     AS status,
  review.text           AS user_review,
  review.rating         AS user_rating,
  user_movie.watched_at AS watched_at,
  user_movie.created_at AS created_at
FROM user_movie
JOIN movie ON user_movie.movie_id = movie.id
LEFT JOIN review
  ON review.user_id = user_movie.user_id
  AND review.movie_id = user_movie.movie_id
WHERE user_movie.user_id = $1
ORDER BY user_movie.created_at ASC
