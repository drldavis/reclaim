DROP INDEX images_upload_status_created_at_idx;

ALTER TABLE images
  DROP CONSTRAINT images_reconcile_claim_check,
  DROP CONSTRAINT images_expected_size_check,
  DROP CONSTRAINT images_upload_status_check,
  DROP COLUMN reconcile_started_at,
  DROP COLUMN reconcile_token,
  DROP COLUMN expected_size,
  DROP COLUMN upload_status;
