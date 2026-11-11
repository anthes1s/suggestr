UPDATE recommendation AS rec
SET rec.status = $2
WHERE rec.id = $1
RETURNING rec.id, rec.user_id, rec.movie_id, rec.status, rec.created_at, rec.updated_at
