-- name: InsertJob :one
INSERT INTO jobs (
  tenant_id, created_by,
  insured_first_name, insured_last_name, insured_phone, insured_email,
  property_address, date_of_loss, date_started,
  insurance_company, policy_number, claim_number,
  adjuster_name, adjuster_phone
)
VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
)
RETURNING *;

-- name: GetJob :one
SELECT * FROM jobs
WHERE id = $1
  AND tenant_id = $2;

-- name: LockJobForReportPublication :one
SELECT id FROM jobs
WHERE id = $1
  AND tenant_id = $2
FOR UPDATE;

-- name: ListJobsByTenant :many
SELECT * FROM jobs
WHERE tenant_id = $1
  AND (
    sqlc.narg('search_patterns')::text[] IS NULL
    OR concat_ws(' ',
         insured_first_name,
         insured_last_name,
         property_address,
         claim_number
       ) ILIKE ALL(sqlc.narg('search_patterns')::text[])
  )
ORDER BY created_at DESC
LIMIT $2
OFFSET $3;

-- name: UpdateJobFields :one
UPDATE jobs
SET
  insured_first_name = COALESCE($3, insured_first_name),
  insured_last_name  = COALESCE($4, insured_last_name),
  insured_phone      = COALESCE($5, insured_phone),
  insured_email      = COALESCE($6, insured_email),
  property_address   = COALESCE($7, property_address),
  date_of_loss       = COALESCE($8, date_of_loss),
  date_started       = COALESCE($9, date_started),
  insurance_company  = COALESCE($10, insurance_company),
  policy_number      = COALESCE($11, policy_number),
  claim_number       = COALESCE($12, claim_number),
  adjuster_name      = COALESCE($13, adjuster_name),
  adjuster_phone     = COALESCE($14, adjuster_phone),
  updated_at         = NOW()
WHERE id = $1
  AND tenant_id = $2
RETURNING *;

-- name: UpdateJobStatus :one
UPDATE jobs
SET status = $3, updated_at = NOW()
WHERE id = $1
  AND tenant_id = $2
RETURNING *;

-- name: UpdateJobWaterCategory :one
UPDATE jobs
SET
  water_category = sqlc.narg('water_category'),
  updated_at = NOW()
WHERE id = sqlc.arg('id')
  AND tenant_id = sqlc.arg('tenant_id')
RETURNING water_category;

-- name: AppendRoom :one
UPDATE jobs
SET
  rooms      = rooms || $3::jsonb,
  updated_at = NOW()
WHERE id = $1
  AND tenant_id = $2
RETURNING *;

-- name: DeleteJob :one
WITH current_report AS (
  SELECT object_key FROM job_reports
	WHERE job_reports.job_id = sqlc.arg('id')
	  AND job_reports.tenant_id = sqlc.arg('tenant_id')
), deleted_job AS (
  DELETE FROM jobs
	WHERE jobs.id = sqlc.arg('id')
	  AND jobs.tenant_id = sqlc.arg('tenant_id')
  RETURNING id
)
SELECT current_report.object_key
FROM deleted_job
LEFT JOIN current_report ON TRUE;
