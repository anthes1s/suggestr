UPDATE users AS u
SET
  u.name = $2,
  u.avatar = $3
WHERE u.id = $1
RETURNING u.id, u.name, u.avatar, u.email, u.created_at
