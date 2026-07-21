-- name: InsertLineItem :one
INSERT INTO line_items (job_id, item_name, item_data)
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

-- name: UpdateLineItemValue :one
UPDATE line_items
SET
  item_data = jsonb_set(
    item_data,
    ARRAY[sqlc.arg('room_id')::text],
    sqlc.arg('value')::jsonb,
    true
  ),
  updated_at = NOW()
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteLineItem :exec
DELETE FROM line_items WHERE id = $1;
