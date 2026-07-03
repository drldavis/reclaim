ALTER TABLE line_items ADD COLUMN item_data JSONB NOT NULL DEFAULT '{}';

UPDATE line_items
SET item_data = COALESCE(
  (
    SELECT jsonb_object_agg(key, jsonb_build_object('count', value, 'booleans', '{}'::jsonb, 'selections', '{}'::jsonb))
    FROM jsonb_each_text(quantities)
  ),
  '{}'::jsonb
);

ALTER TABLE line_items DROP COLUMN quantities;
