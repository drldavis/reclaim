-- name: ListRoomsByJob :many
SELECT r.id, r.job_id, r.name, r.sort_order, r.created_at
FROM rooms r
JOIN jobs j ON j.id = r.job_id
WHERE r.job_id = $1
  AND j.tenant_id = $2
ORDER BY r.sort_order ASC;

-- name: ListRoomsByJobs :many
SELECT r.id, r.job_id, r.name, r.sort_order, r.created_at
FROM rooms r
JOIN jobs j ON j.id = r.job_id
WHERE r.job_id = ANY(sqlc.arg('job_ids')::uuid[])
  AND j.tenant_id = sqlc.arg('tenant_id')
ORDER BY r.job_id, r.sort_order ASC;

-- name: LockJobForRoomMutation :one
SELECT id
FROM jobs
WHERE id = $1
  AND tenant_id = $2
FOR UPDATE;

-- name: InsertRoomAtEnd :exec
INSERT INTO rooms (job_id, name, sort_order)
SELECT sqlc.arg('job_id'), sqlc.arg('name'), COALESCE(MAX(sort_order) + 1, 0)
FROM rooms
WHERE job_id = sqlc.arg('job_id');

-- name: TouchJob :exec
UPDATE jobs
SET updated_at = NOW()
WHERE id = $1
  AND tenant_id = $2;

-- name: LockRoomForDeletion :one
SELECT r.id
FROM rooms r
JOIN jobs j ON j.id = r.job_id
WHERE r.id = $1
  AND r.job_id = $2
  AND j.tenant_id = $3
FOR UPDATE OF r;

-- name: DeleteRoom :exec
DELETE FROM rooms WHERE id = $1 AND job_id = $2;
