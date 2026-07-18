-- name: InsertPendingImage :one
INSERT INTO images (
  id, tenant_id, job_id, room_id, object_key, content_type, created_by,
  upload_status, expected_size
)
VALUES ($1, $2, $3, $4, $5, $6, $7, 'PENDING', $8)
RETURNING *;

-- name: ListImagesByJob :many
SELECT * FROM images
WHERE job_id = $1
  AND tenant_id = $2
  AND upload_status = 'COMPLETE'
ORDER BY created_at ASC;

-- name: GetImage :one
SELECT * FROM images
WHERE id = $1
  AND tenant_id = $2;

-- name: GetImageForJob :one
SELECT * FROM images
WHERE id = $1
  AND job_id = $2
  AND tenant_id = $3;

-- name: CompletePendingImage :one
UPDATE images
SET upload_status = 'COMPLETE'
WHERE id = $1
  AND job_id = $2
  AND tenant_id = $3
  AND upload_status = 'PENDING'
RETURNING *;

-- name: ListStalePendingImages :many
SELECT * FROM images
WHERE upload_status = 'PENDING'
  AND created_at < $1
ORDER BY created_at ASC
LIMIT $2;

-- name: DeletePendingImage :execrows
DELETE FROM images
WHERE id = $1
  AND upload_status = 'PENDING';

-- name: DeleteImage :exec
DELETE FROM images
WHERE id = $1
  AND tenant_id = $2;
