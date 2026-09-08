BEGIN;

-- Development data is intentionally disposable for this pre-production schema
-- change. Existing JSON room IDs and image rows cannot be made relational
-- without a backfill, which is explicitly outside this ticket.
TRUNCATE images;

CREATE TABLE rooms (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id     UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
  name       TEXT NOT NULL,
  sort_order INTEGER NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  CONSTRAINT rooms_name_trimmed_check CHECK (name = btrim(name) AND name <> ''),
  CONSTRAINT rooms_sort_order_check CHECK (sort_order >= 0),
  CONSTRAINT rooms_job_order_unique UNIQUE (job_id, sort_order),
  CONSTRAINT rooms_id_job_unique UNIQUE (id, job_id)
);
CREATE INDEX rooms_job_id_idx ON rooms(job_id);

ALTER TABLE images
  ALTER COLUMN room_id TYPE UUID USING room_id::uuid;

ALTER TABLE images
  ADD CONSTRAINT images_room_job_fkey
    FOREIGN KEY (room_id, job_id) REFERENCES rooms(id, job_id) ON DELETE CASCADE;

DROP INDEX IF EXISTS images_tenant_id_idx;
CREATE INDEX images_tenant_id_idx ON images(tenant_id);

ALTER TABLE jobs DROP COLUMN rooms;

COMMIT;
