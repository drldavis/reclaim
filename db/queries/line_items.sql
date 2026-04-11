-- name: InsertLineItem :one
INSERT INTO line_items (job_id, item_name, quantities)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetLineItem :one
SELECT li.*
FROM line_items li
JOIN jobs j ON j.id = li.job_id
WHERE li.id = $1
  AND j.tenant_id = $2;

-- name: ListLineItemsByJob :many
SELECT li.*
FROM line_items li
JOIN jobs j ON j.id = li.job_id
WHERE li.job_id = $1
  AND j.tenant_id = $2
ORDER BY li.created_at ASC;

-- name: UpdateLineItemQuantities :one
UPDATE line_items
SET
  quantities = quantities || $2::jsonb,
  updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteLineItem :exec
DELETE FROM line_items WHERE id = $1;
