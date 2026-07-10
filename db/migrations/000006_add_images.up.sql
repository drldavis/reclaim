CREATE TABLE images (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id    UUID NOT NULL REFERENCES tenants(id),
  job_id       UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
  room_id      TEXT NOT NULL,
  object_key   TEXT NOT NULL,
  content_type TEXT NOT NULL,
  created_by   UUID NOT NULL REFERENCES users(id),
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX ON images(job_id);
CREATE INDEX ON images(tenant_id);
