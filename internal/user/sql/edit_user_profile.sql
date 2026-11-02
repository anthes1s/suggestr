UPDATE users AS u
SET
  name = COALESCE(NULLIF($2, ''), u.name),
  avatar = COALESCE(NULLIF($3, ''), u.avatar)
WHERE u.id = $1
RETURNING u.id, u.name, u.email, u.avatar, u.created_at
