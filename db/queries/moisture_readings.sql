-- name: GetRoomMoistureReadings :one
SELECT r.moisture_readings
FROM rooms r
JOIN jobs j ON j.id = r.job_id
WHERE r.id = sqlc.arg('room_id')
  AND r.job_id = sqlc.arg('job_id')
  AND j.tenant_id = sqlc.arg('tenant_id');

-- name: LockRoomMoistureReadings :one
SELECT r.moisture_readings
FROM rooms r
JOIN jobs j ON j.id = r.job_id
WHERE r.id = sqlc.arg('room_id')
  AND r.job_id = sqlc.arg('job_id')
  AND j.tenant_id = sqlc.arg('tenant_id')
FOR UPDATE OF r;

-- name: UpdateRoomMoistureReadings :one
UPDATE rooms r
SET moisture_readings = sqlc.arg('moisture_readings')
FROM jobs j
WHERE r.id = sqlc.arg('room_id')
  AND r.job_id = sqlc.arg('job_id')
  AND j.id = r.job_id
  AND j.tenant_id = sqlc.arg('tenant_id')
RETURNING r.moisture_readings;
