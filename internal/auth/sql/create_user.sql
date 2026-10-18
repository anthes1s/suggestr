-- $1 Name
-- $2 Email
-- $3 Hashed password
INSERT INTO users (
  name, 
  email, 
  hash
  )
VALUES ($1, $2, $3)
RETURNING created_at, updated_at, id, name, email
