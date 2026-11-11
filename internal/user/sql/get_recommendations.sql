SELECT id, user_id, movie_id, status, created_at, updated_at
FROM recommendation
WHERE user_id = $1 AND status NOT 'pending';
