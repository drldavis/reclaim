-- name: InsertJob :one
INSERT INTO jobs (
  tenant_id, created_by,
  insured_name, insured_phone, insured_email,
  property_address, date_of_loss, date_started,
  insurance_company, policy_number, claim_number,
  adjuster_name, adjuster_phone
)
VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
)
RETURNING *;

-- name: GetJob :one
SELECT * FROM jobs
WHERE id = $1
  AND tenant_id = $2;

-- name: ListJobsByTenant :many
SELECT * FROM jobs
WHERE tenant_id = $1
ORDER BY created_at DESC
LIMIT $2
OFFSET $3;

-- name: UpdateJobFields :one
UPDATE jobs
SET
  insured_name      = COALESCE($3, insured_name),
  insured_phone     = COALESCE($4, insured_phone),
  insured_email     = COALESCE($5, insured_email),
  property_address  = COALESCE($6, property_address),
  date_of_loss      = COALESCE($7, date_of_loss),
  date_started      = COALESCE($8, date_started),
  insurance_company = COALESCE($9, insurance_company),
  policy_number     = COALESCE($10, policy_number),
  claim_number      = COALESCE($11, claim_number),
  adjuster_name     = COALESCE($12, adjuster_name),
  adjuster_phone    = COALESCE($13, adjuster_phone),
  updated_at        = NOW()
WHERE id = $1
  AND tenant_id = $2
RETURNING *;

-- name: UpdateJobStatus :one
UPDATE jobs
SET status = $3, updated_at = NOW()
WHERE id = $1
  AND tenant_id = $2
RETURNING *;

-- name: AppendRoom :one
UPDATE jobs
SET
  rooms      = rooms || $3::jsonb,
  updated_at = NOW()
WHERE id = $1
  AND tenant_id = $2
RETURNING *;

-- name: ArchiveJob :exec
UPDATE jobs
SET status = 'archived', updated_at = NOW()
WHERE id = $1
  AND tenant_id = $2;
