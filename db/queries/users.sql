-- name: UpsertUser :one
INSERT INTO users (tenant_id, clerk_user_id, email, name)
VALUES ($1, $2, $3, $4)
ON CONFLICT (clerk_user_id) DO UPDATE
  SET email = EXCLUDED.email,
      name  = EXCLUDED.name
RETURNING *;

-- name: GetUser :one
SELECT * FROM users
WHERE id = $1;
