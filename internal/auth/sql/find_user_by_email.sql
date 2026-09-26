SELECT id, name, email, hash, created_at, updated_at
FROM users
WHERE email = $1
