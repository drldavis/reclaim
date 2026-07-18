DROP INDEX images_upload_status_created_at_idx;

ALTER TABLE images
  DROP CONSTRAINT images_pending_expected_size_check,
  DROP CONSTRAINT images_expected_size_check,
  DROP CONSTRAINT images_upload_status_check,
  DROP COLUMN expected_size,
  DROP COLUMN upload_status;
