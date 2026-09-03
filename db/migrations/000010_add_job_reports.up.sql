CREATE TABLE job_reports (
  job_id       UUID PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
  tenant_id    UUID NOT NULL REFERENCES tenants(id),
  object_key   TEXT NOT NULL,
  generated_at TIMESTAMPTZ NOT NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ON job_reports(tenant_id);
