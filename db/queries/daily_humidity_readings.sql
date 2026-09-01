-- name: ListDailyHumidityReadingsByJob :many
SELECT daily_humidity_readings.*
FROM daily_humidity_readings
JOIN jobs ON jobs.id = daily_humidity_readings.job_id
WHERE daily_humidity_readings.job_id = sqlc.arg('job_id')
  AND jobs.tenant_id = sqlc.arg('tenant_id')
ORDER BY daily_humidity_readings.logged_date DESC;

-- name: InsertDailyHumidityReading :one
INSERT INTO daily_humidity_readings (job_id, logged_date, readings)
SELECT jobs.id, sqlc.arg('logged_date'), sqlc.arg('readings')
FROM jobs
WHERE jobs.id = sqlc.arg('job_id')
  AND jobs.tenant_id = sqlc.arg('tenant_id')
RETURNING *;

-- name: ReplaceDailyHumidityReading :one
UPDATE daily_humidity_readings
SET
  logged_date = sqlc.arg('logged_date'),
  readings = sqlc.arg('readings'),
  updated_at = NOW()
FROM jobs
WHERE daily_humidity_readings.id = sqlc.arg('id')
  AND daily_humidity_readings.job_id = sqlc.arg('job_id')
  AND jobs.id = daily_humidity_readings.job_id
  AND jobs.tenant_id = sqlc.arg('tenant_id')
RETURNING daily_humidity_readings.*;

-- name: DeleteDailyHumidityReading :execrows
DELETE FROM daily_humidity_readings
USING jobs
WHERE daily_humidity_readings.id = sqlc.arg('id')
  AND daily_humidity_readings.job_id = sqlc.arg('job_id')
  AND jobs.id = daily_humidity_readings.job_id
  AND jobs.tenant_id = sqlc.arg('tenant_id');
