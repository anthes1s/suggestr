DELETE FROM user_movie AS um
USING movie AS m
WHERE um.user_id = $1 AND um.movie_id = $2 AND m.id = um.movie_id
RETURNING um.id, um.movie_id, m.name, um.status, um.created_at; 
