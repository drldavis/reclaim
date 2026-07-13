-- name: UpsertUser :one
INSERT INTO users (tenant_id, clerk_user_id, email, name)
VALUES ($1, $2, $3, $4)
ON CONFLICT (clerk_user_id) DO UPDATE
  SET tenant_id = EXCLUDED.tenant_id
RETURNING *;

-- name: GetUser :one
SELECT * FROM users
WHERE id = $1;

-- name: GetUserWithTenantByClerkID :one
SELECT u.id, u.tenant_id, t.clerk_org_id
FROM users u
JOIN tenants t ON t.id = u.tenant_id
WHERE u.clerk_user_id = $1;

-- name: UpdateUserName :one
UPDATE users
SET name = $2
WHERE id = $1 AND tenant_id = $3
RETURNING *;
