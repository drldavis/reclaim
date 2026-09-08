BEGIN;

TRUNCATE images;

DROP INDEX IF EXISTS images_room_job_tenant_idx;
ALTER TABLE images DROP CONSTRAINT images_room_job_fkey;
ALTER TABLE images
  ALTER COLUMN room_id TYPE TEXT USING room_id::text;

DROP INDEX IF EXISTS rooms_job_id_idx;
DROP TABLE rooms;

ALTER TABLE jobs
  ADD COLUMN rooms JSONB NOT NULL DEFAULT '[]';

COMMIT;
