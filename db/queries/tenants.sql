-- name: UpsertTenant :one
INSERT INTO tenants (clerk_org_id, name)
VALUES ($1, $2)
ON CONFLICT (clerk_org_id) DO UPDATE
  SET name = COALESCE(NULLIF(EXCLUDED.name, ''), tenants.name)
RETURNING *;

-- name: GetTenant :one
SELECT * FROM tenants
WHERE id = $1;
