-- expected_size records the signed Content-Length so confirmation and
-- reconciliation can verify the R2 object. Existing COMPLETE rows predate
-- that verification, so their expected size remains unknown.
ALTER TABLE images
  ADD COLUMN upload_status TEXT NOT NULL DEFAULT 'COMPLETE',
  ADD COLUMN expected_size BIGINT;

ALTER TABLE images
  ADD CONSTRAINT images_upload_status_check
    CHECK (upload_status IN ('PENDING', 'COMPLETE')),
  ADD CONSTRAINT images_expected_size_check
    CHECK (expected_size IS NULL OR (expected_size > 0 AND expected_size <= 15728640)),
  ADD CONSTRAINT images_pending_expected_size_check
    CHECK (upload_status = 'COMPLETE' OR expected_size IS NOT NULL);

ALTER TABLE images
  ALTER COLUMN upload_status DROP DEFAULT;

CREATE INDEX images_upload_status_created_at_idx
  ON images(upload_status, created_at);
