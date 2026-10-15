UPDATE user_movie AS um
SET status = $3
FROM movie AS m
WHERE um.user_id = $1 AND um.movie_id = $2 AND m.id = um.movie_id
RETURNING um.id, um.movie_id, m.name, um.status, um.created_at;
