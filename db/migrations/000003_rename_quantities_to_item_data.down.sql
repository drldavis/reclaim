ALTER TABLE line_items ADD COLUMN quantities JSONB NOT NULL DEFAULT '{}';

UPDATE line_items
SET quantities = COALESCE(
  (
    SELECT jsonb_object_agg(key, value->>'count')
    FROM jsonb_each(item_data)
  ),
  '{}'::jsonb
);

ALTER TABLE line_items DROP COLUMN item_data;
