SELECT
  id,
  name,
  avatar,
  email,
  created_at
FROM users
WHERE id = $1
