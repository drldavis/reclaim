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

-- name: UpdateLineItemRoomValue :one
UPDATE line_items li
SET
  item_data = jsonb_set(
    li.item_data,
    ARRAY[sqlc.arg('room_id')::text],
    sqlc.arg('value')::jsonb,
    true
  ),
  updated_at = NOW()
WHERE li.id = sqlc.arg('id')
  AND EXISTS (
    SELECT 1 FROM jobs j
    WHERE j.id = li.job_id AND j.tenant_id = sqlc.arg('tenant_id')
  )
  AND EXISTS (
    SELECT 1 FROM rooms r
    WHERE r.id = sqlc.arg('room_id')::uuid AND r.job_id = li.job_id
  )
RETURNING li.*;

-- name: DeleteLineItem :exec
DELETE FROM line_items WHERE id = $1;

-- name: RemoveLineItemRoomValue :exec
WITH deleted_items AS (
  DELETE FROM line_items
  WHERE job_id = sqlc.arg('job_id')
    AND item_data ? sqlc.arg('room_id')::text
    AND (item_data - sqlc.arg('room_id')::text) = '{}'::jsonb
  RETURNING id
)
UPDATE line_items AS li
SET item_data = li.item_data - sqlc.arg('room_id')::text,
    updated_at = NOW()
WHERE li.job_id = sqlc.arg('job_id')
  AND li.item_data ? sqlc.arg('room_id')::text
  AND li.id NOT IN (SELECT id FROM deleted_items);
