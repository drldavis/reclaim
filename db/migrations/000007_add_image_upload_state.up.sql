ALTER TABLE images
  ADD COLUMN upload_status TEXT NOT NULL DEFAULT 'COMPLETE',
  ADD COLUMN expected_size BIGINT,
  ADD COLUMN reconcile_token UUID,
  ADD COLUMN reconcile_started_at TIMESTAMPTZ;

ALTER TABLE images
  ADD CONSTRAINT images_upload_status_check
    CHECK (upload_status IN ('PENDING', 'COMPLETE')),
  ADD CONSTRAINT images_expected_size_check
    CHECK (expected_size IS NULL OR (expected_size > 0 AND expected_size <= 15728640)),
  ADD CONSTRAINT images_reconcile_claim_check
    CHECK (
      (reconcile_token IS NULL AND reconcile_started_at IS NULL)
      OR
      (upload_status = 'PENDING' AND reconcile_token IS NOT NULL AND reconcile_started_at IS NOT NULL)
    );

CREATE INDEX images_upload_status_created_at_idx
  ON images(upload_status, created_at);
