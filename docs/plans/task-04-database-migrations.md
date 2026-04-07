# Plan: Task 4 — Database Migrations

## Context
The repo has a `db/migrations/` directory (currently empty) and a Makefile with `migrate-up` / `migrate-down` targets pointing at it. This task writes the initial schema migration and wires up auto-migration on API startup in dev. In prod, migrations will run as a CI pre-deploy step (task 9).

`tasks.task_type` is `TEXT NOT NULL` for now — the enum values will be added once open questions Q2/Q3 are resolved. All other fields in the schema are considered stable.

---

## Files to Create

### `db/migrations/000001_init.up.sql`

```sql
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
  id                        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id                 UUID NOT NULL REFERENCES tenants(id),
  created_by                UUID NOT NULL REFERENCES users(id),
  status                    TEXT NOT NULL DEFAULT 'active'
                              CHECK (status IN ('active', 'completed', 'archived')),
  insured_name              TEXT,
  insured_phone             TEXT,
  insured_email             TEXT,
  property_address          TEXT,
  date_of_loss              DATE,
  date_started              DATE,
  insurance_company         TEXT,
  policy_number             TEXT,
  claim_number              TEXT,
  adjuster_name             TEXT,
  adjuster_phone            TEXT,
  rooms                     JSONB NOT NULL DEFAULT '[]',
  work_auth_signed          BOOLEAN NOT NULL DEFAULT FALSE,
  health_disclosure_signed  BOOLEAN NOT NULL DEFAULT FALSE,
  early_equip_removal       BOOLEAN NOT NULL DEFAULT FALSE,
  created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX ON jobs(tenant_id);
CREATE INDEX ON jobs(status);

CREATE TABLE tasks (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id         UUID NOT NULL REFERENCES jobs(id),
  created_by     UUID NOT NULL REFERENCES users(id),
  task_type      TEXT NOT NULL,
  description    TEXT,
  location       TEXT,
  signed_off_by  UUID REFERENCES users(id),
  signed_off_at  TIMESTAMPTZ,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX ON tasks(job_id);

CREATE TABLE photos (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  task_id        UUID NOT NULL REFERENCES tasks(id),
  uploaded_by    UUID NOT NULL REFERENCES users(id),
  r2_object_key  TEXT NOT NULL,
  confirmed      BOOLEAN NOT NULL DEFAULT FALSE,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX ON photos(task_id);

CREATE TABLE documents (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id         UUID NOT NULL REFERENCES jobs(id),
  created_by     UUID NOT NULL REFERENCES users(id),
  doc_type       TEXT NOT NULL
                   CHECK (doc_type IN ('daily_log', 'demo_sheet', 'moisture_point', 'equipment_log')),
  data           JSONB NOT NULL DEFAULT '{}',
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX ON documents(job_id);
CREATE INDEX ON documents(doc_type);

CREATE TABLE submission_packets (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id         UUID NOT NULL REFERENCES jobs(id),
  generated_by   UUID NOT NULL REFERENCES users(id),
  r2_object_key  TEXT NOT NULL,
  generated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX ON submission_packets(job_id);
```

### `db/migrations/000001_init.down.sql`

Drop tables in reverse dependency order so foreign key constraints are never violated. No `CASCADE` needed.

```sql
DROP TABLE IF EXISTS submission_packets;
DROP TABLE IF EXISTS documents;
DROP TABLE IF EXISTS photos;
DROP TABLE IF EXISTS tasks;
DROP TABLE IF EXISTS jobs;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS tenants;
```

---

## Go Dependency

Add golang-migrate with the Postgres driver:

```
go get github.com/golang-migrate/migrate/v4
go get github.com/golang-migrate/migrate/v4/database/postgres
go get github.com/golang-migrate/migrate/v4/source/file
```

---

## Auto-Migration on Startup (dev only)

Update `cmd/api/main.go` to run `migrate.Up()` on startup, but only when `APP_ENV` is not `production`. In prod, migrations run as a CI pre-deploy step (task 9) — the API never needs to migrate itself there.

```go
func runMigrations(databaseURL string) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		slog.Error("failed to open db for migrations", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		slog.Error("failed to create migrate driver", "error", err)
		os.Exit(1)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://db/migrations",
		"postgres",
		driver,
	)
	if err != nil {
		slog.Error("failed to create migrator", "error", err)
		os.Exit(1)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}

	slog.Info("migrations applied")
}

func main() {
	// ...
	if os.Getenv("APP_ENV") != "production" {
		runMigrations(os.Getenv("DATABASE_URL"))
	}
	// ... rest of startup
}
```

Notes:
- `migrate.ErrNoChange` is not an error — it means the DB is already up to date. This is explicitly handled so re-running is a no-op.
- `file://db/migrations` is resolved relative to the working directory where the binary runs. In dev (`make dev` from repo root) this resolves correctly.
- In prod, set `APP_ENV=production` as an environment variable in Railway. Migrations run via CI before deploy (task 9) — the startup call is skipped entirely.
- `github.com/lib/pq` is the Postgres driver for the migrate library; add it with `go get github.com/lib/pq` if not already present. (The main pgx/v5 pool added in task 5 is separate.)

---

## Verification
- [ ] `make migrate-up` applies the migration cleanly against a fresh local DB (no errors)
- [ ] `psql $DATABASE_URL -c '\dt'` shows all 7 tables: `tenants`, `users`, `jobs`, `tasks`, `photos`, `documents`, `submission_packets`
- [ ] `make migrate-up` a second time is a no-op (exits 0, no error)
- [ ] `make migrate-down` rolls back cleanly — all 7 tables are dropped
- [ ] `make migrate-up` after a rollback re-applies cleanly
- [ ] `make dev` starts without errors and logs `migrations applied`
- [ ] Indexes and constraints match the schema in `tech_spec.md` Section 2 (verify with `\d <table>` in psql)
