UPDATE user_movie AS um
SET 
  status = $3,
  watched_at = $4
FROM movie AS m
WHERE um.user_id = $1 AND um.movie_id = $2 AND m.id = um.movie_id
RETURNING um.id, um.movie_id, m.name, um.status, um.watched_at, um.created_at;
