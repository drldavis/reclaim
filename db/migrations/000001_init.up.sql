CREATE TABLE tenants (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  clerk_org_id   TEXT NOT NULL UNIQUE,
  name           TEXT NOT NULL,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE users (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      UUID NOT NULL REFERENCES tenants(id),
  clerk_user_id  TEXT NOT NULL UNIQUE,
  email          TEXT NOT NULL,
  name           TEXT NOT NULL,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX ON users(tenant_id);

CREATE TABLE jobs (
  id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id          UUID NOT NULL REFERENCES tenants(id),
  created_by         UUID NOT NULL REFERENCES users(id),
  status             TEXT NOT NULL DEFAULT 'active'
                       CHECK (status IN ('active', 'completed', 'archived')),
  insured_name       TEXT,
  insured_phone      TEXT,
  insured_email      TEXT,
  property_address   TEXT,
  date_of_loss       DATE,
  date_started       DATE,
  insurance_company  TEXT,
  policy_number      TEXT,
  claim_number       TEXT,
  adjuster_name      TEXT,
  adjuster_phone     TEXT,
  rooms              JSONB NOT NULL DEFAULT '[]',
  created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX ON jobs(tenant_id);
CREATE INDEX ON jobs(status);

CREATE TABLE line_items (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id      UUID NOT NULL REFERENCES jobs(id),
  item_name   TEXT NOT NULL,
  quantities  JSONB NOT NULL DEFAULT '{}',
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX ON line_items(job_id);
CREATE UNIQUE INDEX ON line_items(job_id, item_name);
