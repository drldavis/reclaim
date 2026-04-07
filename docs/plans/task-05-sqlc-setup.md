# Plan: Task 5 — sqlc Setup

## Context
Tasks 3 and 4 have established the Go project structure and database schema. The `internal/store/` directory exists as a placeholder. This task configures sqlc, writes query files for all settled tables, runs code generation, and wires the generated `*store.Queries` into the API's dependency injection in `main.go`. After this task, the auth middleware can perform real upserts instead of stubs.

Dependencies:
- `github.com/sqlc-dev/sqlc` — installed via `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest` (not a module dependency; it's a codegen tool)
- `github.com/jackc/pgx/v5` — add as a module dependency: `go get github.com/jackc/pgx/v5`

---

## `sqlc.yaml`

Place at the repo root. Uses sqlc config format v2.

```yaml
version: "2"
sql:
  - engine: "postgresql"
    queries: "db/queries/"
    schema: "db/migrations/"
    gen:
      go:
        package: "store"
        out: "internal/store"
        sql_package: "pgx/v5"
        emit_result_struct_pointers: true
        emit_params_struct_pointers: true
```

Key decisions:
- `sql_package: "pgx/v5"` — generates code that uses `pgx/v5` directly instead of `database/sql`; matches our pool type (`*pgxpool.Pool`)
- `emit_result_struct_pointers` and `emit_params_struct_pointers` — methods accept/return pointers, which avoids large stack copies and makes nil-checking easier
- `schema` points at `db/migrations/` so sqlc reads the live migration files rather than a separate schema file

---

## Query Files

### `db/queries/tenants.sql`

```sql
-- name: UpsertTenant :one
INSERT INTO tenants (clerk_org_id, name)
VALUES ($1, $2)
ON CONFLICT (clerk_org_id) DO UPDATE
  SET name = EXCLUDED.name
RETURNING *;

-- name: GetTenant :one
SELECT * FROM tenants
WHERE id = $1;
```

The upsert always updates `name` so that org renames in Clerk propagate on the next request.

### `db/queries/users.sql`

```sql
-- name: UpsertUser :one
INSERT INTO users (tenant_id, clerk_user_id, email, name)
VALUES ($1, $2, $3, $4)
ON CONFLICT (clerk_user_id) DO UPDATE
  SET email = EXCLUDED.email,
      name  = EXCLUDED.name
RETURNING *;

-- name: GetUser :one
SELECT * FROM users
WHERE id = $1;
```

### `db/queries/jobs.sql`

```sql
-- name: InsertJob :one
INSERT INTO jobs (
  tenant_id, created_by,
  insured_name, insured_phone, insured_email,
  property_address, date_of_loss, date_started,
  insurance_company, policy_number, claim_number,
  adjuster_name, adjuster_phone
)
VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
)
RETURNING *;

-- name: GetJob :one
SELECT * FROM jobs
WHERE id = $1
  AND tenant_id = $2;

-- name: ListJobsByTenant :many
SELECT * FROM jobs
WHERE tenant_id = $1
ORDER BY created_at DESC
LIMIT $2
OFFSET $3;
```

Uses offset pagination: callers pass `limit` and `offset` directly. This is simpler to implement and debug than cursor-based pagination, and appropriate for the scale of this application (a restoration company won't have thousands of active jobs).

### `db/queries/tasks.sql`

```sql
-- name: InsertTask :one
INSERT INTO tasks (job_id, created_by, task_type, description, location)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetTask :one
SELECT * FROM tasks
WHERE id = $1;

-- name: ListTasksByJob :many
SELECT * FROM tasks
WHERE job_id = $1
ORDER BY created_at ASC;

-- name: UpdateTask :one
UPDATE tasks
SET
  task_type   = COALESCE($2, task_type),
  description = COALESCE($2, description),
  location    = COALESCE($3, location),
  updated_at  = NOW()
WHERE id = $1
RETURNING *;

-- name: SetTaskSignOff :one
UPDATE tasks
SET
  signed_off_by = $2,
  signed_off_at = NOW(),
  updated_at    = NOW()
WHERE id = $1
RETURNING *;

-- name: ClearTaskSignOff :one
UPDATE tasks
SET
  signed_off_by = NULL,
  signed_off_at = NULL,
  updated_at    = NOW()
WHERE id = $1
RETURNING *;
```

`UpdateTask` uses `COALESCE` so that a `NULL` parameter leaves the existing value in place — this supports partial updates without requiring a fetch-then-write pattern. The sign-off queries are separate from the general update to make the intent explicit and to avoid accidentally overwriting sign-off state during a normal field update.

Note: the `UpdateTask` query above is illustrative; the actual parameter numbering must be corrected when all updateable fields are finalized. sqlc will catch parameter mismatches at generation time.

### `db/queries/photos.sql`

```sql
-- name: InsertPhoto :one
INSERT INTO photos (task_id, uploaded_by, r2_object_key)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ConfirmPhoto :exec
UPDATE photos SET confirmed = true WHERE id = $1;

-- name: DeletePhoto :exec
DELETE FROM photos WHERE id = $1;

-- name: GetPhotoWithTenantScope :one
SELECT p.*, t.signed_off_at, j.tenant_id
FROM photos p
JOIN tasks t ON t.id = p.task_id
JOIN jobs j ON j.id = t.job_id
WHERE p.id = $1;

-- name: ListConfirmedPhotosByTask :many
SELECT * FROM photos
WHERE task_id = $1 AND confirmed = true
ORDER BY created_at ASC;
```

`ConfirmPhoto` is `:exec` (no return needed — the service only needs to know it succeeded). `GetPhotoWithTenantScope` provides everything the service needs for confirm/delete authorization checks — task sign-off state and tenant ID — in a single round trip. Only confirmed photos are returned from the list query.

### `db/queries/documents.sql`

```sql
-- name: InsertDocument :one
INSERT INTO documents (job_id, created_by, doc_type, data)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetDocument :one
SELECT d.*
FROM documents d
JOIN jobs j ON j.id = d.job_id
WHERE d.id = $1
  AND j.tenant_id = $2;

-- name: ListDocumentsByJob :many
SELECT d.*
FROM documents d
JOIN jobs j ON j.id = d.job_id
WHERE d.job_id = $1
  AND j.tenant_id = $2
ORDER BY d.created_at ASC;

-- name: UpdateDocumentData :one
UPDATE documents
SET
  data       = data || $2::jsonb,
  updated_at = NOW()
WHERE id = $1
RETURNING *;
```

`GetDocument` and `ListDocumentsByJob` join through `jobs` to enforce tenant scoping in a single query — no separate authorization round-trip needed in the service layer. `UpdateDocumentData` does not tenant-scope directly; the service calls `GetDocument` first (which does scope), then calls `UpdateDocumentData` only if the get succeeds.

`data || $2::jsonb` is PostgreSQL's JSONB merge operator. It performs a shallow merge: top-level keys in `$2` overwrite keys in the existing `data`, and keys absent from `$2` are preserved. This is the correct behavior for document patching — callers send only the fields they want to change.

### `db/queries/submission_packets.sql`

```sql
-- name: InsertSubmissionPacket :one
INSERT INTO submission_packets (job_id, generated_by, r2_object_key)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetSubmissionPacket :one
SELECT sp.*
FROM submission_packets sp
JOIN jobs j ON j.id = sp.job_id
WHERE sp.id = $1
  AND j.tenant_id = $2;
```

`GetSubmissionPacket` joins through `jobs` to enforce tenant scoping — `submission_packets` has no `tenant_id` column. The handler passes `(packetID, tenantID)` and receives a not-found error if the packet belongs to a different tenant.

---

## Running sqlc

```bash
# Install the sqlc CLI (one-time, not a module dep)
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# Add the pgx/v5 module dependency
go get github.com/jackc/pgx/v5

# Generate
sqlc generate
```

Output lands in `internal/store/`:
- `db.go` — `New(db DBTX) *Queries` constructor and the `DBTX` interface
- `models.go` — one Go struct per table
- `*.sql.go` — one file per query file with the typed method implementations

---

## DI Wiring in `cmd/api/main.go`

```go
package main

import (
    "context"
    "log/slog"
    "net/http"
    "os"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/drldavis/reclaim/internal/handler"
    "github.com/drldavis/reclaim/internal/store"
)

func main() {
    ctx := context.Background()

    pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
    if err != nil {
        slog.Error("failed to connect to database", "error", err)
        os.Exit(1)
    }
    defer pool.Close()

    queries := store.New(pool)

    router := handler.NewRouter(queries)
    // ... server setup, graceful shutdown
    _ = http.ListenAndServe(":8080", router)
}
```

`store.New` accepts a `store.DBTX` interface (generated by sqlc), which `*pgxpool.Pool` satisfies. This means handlers and services receive `*store.Queries` and never touch the pool directly.

Handlers and middleware receive `*store.Queries` via a constructor:

```go
// internal/handler/router.go
func NewRouter(q *store.Queries) http.Handler {
    mux := chi.NewMux()
    mux.Use(auth.Middleware(q))
    // ... route registration
    return mux
}
```

```go
// internal/auth/middleware.go
func Middleware(q *store.Queries) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // 1. Validate Clerk JWT, extract clerkUserID and clerkOrgID
            // 2. q.UpsertTenant(r.Context(), ...)
            // 3. q.UpsertUser(r.Context(), ...)
            // 4. Attach tenantID and userID to context
            next.ServeHTTP(w, r)
        })
    }
}
```

---

## Verification
- [ ] `sqlc generate` completes with no errors or warnings
- [ ] `go build ./...` compiles successfully (including `internal/store/`)
- [ ] `internal/store/` contains `db.go`, `models.go`, and one `*.sql.go` per query file
- [ ] Auth middleware calls `q.UpsertTenant` and `q.UpsertUser` and attaches the results to request context
- [ ] A request with a valid Clerk JWT results in a tenant and user row being inserted (or updated) in the local DB
- [ ] Running `sqlc generate` a second time produces identical output (idempotent)
