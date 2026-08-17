-- name: ListDailyMoistureEntriesByJob :many
SELECT daily_moisture_entries.*
FROM daily_moisture_entries
JOIN jobs ON jobs.id = daily_moisture_entries.job_id
WHERE daily_moisture_entries.job_id = sqlc.arg('job_id')
  AND jobs.tenant_id = sqlc.arg('tenant_id')
ORDER BY daily_moisture_entries.logged_date DESC;

-- name: InsertDailyMoistureEntry :one
INSERT INTO daily_moisture_entries (job_id, logged_date, readings)
SELECT jobs.id, sqlc.arg('logged_date'), sqlc.arg('readings')
FROM jobs
WHERE jobs.id = sqlc.arg('job_id')
  AND jobs.tenant_id = sqlc.arg('tenant_id')
RETURNING *;

-- name: ReplaceDailyMoistureEntry :one
UPDATE daily_moisture_entries
SET
  logged_date = sqlc.arg('logged_date'),
  readings = sqlc.arg('readings'),
  updated_at = NOW()
FROM jobs
WHERE daily_moisture_entries.id = sqlc.arg('id')
  AND daily_moisture_entries.job_id = sqlc.arg('job_id')
  AND jobs.id = daily_moisture_entries.job_id
  AND jobs.tenant_id = sqlc.arg('tenant_id')
RETURNING daily_moisture_entries.*;

-- name: DeleteDailyMoistureEntry :execrows
DELETE FROM daily_moisture_entries
USING jobs
WHERE daily_moisture_entries.id = sqlc.arg('id')
  AND daily_moisture_entries.job_id = sqlc.arg('job_id')
  AND jobs.id = daily_moisture_entries.job_id
  AND jobs.tenant_id = sqlc.arg('tenant_id');
