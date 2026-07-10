-- name: InsertImage :one
INSERT INTO images (tenant_id, job_id, room_id, object_key, content_type, created_by)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListImagesByJob :many
SELECT * FROM images
WHERE job_id = $1
  AND tenant_id = $2
ORDER BY created_at ASC;

-- name: GetImage :one
SELECT * FROM images
WHERE id = $1
  AND tenant_id = $2;

-- name: DeleteImage :exec
DELETE FROM images
WHERE id = $1
  AND tenant_id = $2;
