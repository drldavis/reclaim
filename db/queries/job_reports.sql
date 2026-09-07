-- name: GetJobReport :one
SELECT * FROM job_reports
WHERE job_id = $1
  AND tenant_id = $2;

-- name: UpsertJobReport :one
INSERT INTO job_reports (job_id, tenant_id, object_key, filename, generated_at)
SELECT $1, $2, $3, $4, $5
FROM jobs
WHERE jobs.id = $1
  AND jobs.tenant_id = $2
ON CONFLICT (job_id) DO UPDATE
  SET object_key   = EXCLUDED.object_key,
      filename     = EXCLUDED.filename,
      generated_at = EXCLUDED.generated_at,
      updated_at   = NOW()
WHERE job_reports.tenant_id = EXCLUDED.tenant_id
RETURNING *;
