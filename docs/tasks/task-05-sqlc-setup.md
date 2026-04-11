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

### `db/queries/line_items.sql`

```sql
-- name: InsertLineItem :one
INSERT INTO line_items (job_id, item_name, quantities)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetLineItem :one
SELECT li.*
FROM line_items li
JOIN jobs j ON j.id = li.job_id
WHERE li.id = $1
  AND j.tenant_id = $2;

-- name: ListLineItemsByJob :many
SELECT li.*
FROM line_items li
JOIN jobs j ON j.id = li.job_id
WHERE li.job_id = $1
  AND j.tenant_id = $2
ORDER BY li.created_at ASC;

-- name: UpdateLineItemQuantities :one
UPDATE line_items
SET
  quantities = quantities || $2::jsonb,
  updated_at      = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteLineItem :exec
DELETE FROM line_items WHERE id = $1;
```

`GetLineItem` and `ListLineItemsByJob` join through `jobs` to enforce tenant scoping in a single query — no separate authorization round-trip needed in the service layer. `UpdateLineItemQuantities` uses the JSONB merge operator (`||`) which performs a shallow merge: room IDs in `$2` overwrite existing entries, and room IDs absent from `$2` are preserved. `DeleteLineItem` is `:exec` (no return needed).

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
- `*.sql.go` — one file per query file with the typed method implementations (`tenants.sql.go`, `users.sql.go`, `jobs.sql.go`, `line_items.sql.go`)

---

## DI Wiring in `cmd/api/main.go`

```go
package main

import (
    "context"
    "log/slog"
    "os"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/labstack/echo/v4"
    "github.com/drldavis/reclaim/internal/handler"
    "github.com/drldavis/reclaim/internal/middleware"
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

    e := echo.New()
    e.HideBanner = true

    // Unprotected routes
    e.GET("/health", handler.Health)

    // Protected routes — everything under /api/v1 requires a valid Clerk JWT
    api := e.Group("/api/v1")
    api.Use(middleware.Auth(queries))

    // Route registration (tasks 6+):
    // api.GET("/jobs", jobHandler.List)
    // ...

    // ... graceful shutdown (established in task 3)
}
```

`store.New` accepts a `store.DBTX` interface (generated by sqlc), which `*pgxpool.Pool` satisfies. This means handlers and services receive `*store.Queries` and never touch the pool directly.

The auth middleware is updated to accept `*store.Queries` so it can perform real upserts:

```go
// internal/middleware/auth.go
func Auth(q *store.Queries) echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            // 1. Validate Clerk JWT, extract clerkUserID and clerkOrgID
            // 2. q.UpsertTenant(c.Request().Context(), ...)
            // 3. q.UpsertUser(c.Request().Context(), ...)
            // 4. c.Set(middleware.ContextKeyTenantID, tenantID)
            //    c.Set(middleware.ContextKeyUserID, userID)
            return next(c)
        }
    }
}
```

This replaces the zero-argument `Auth` stub from task 3 with the real dependency-injected version.

---

## Verification
- [ ] `sqlc generate` completes with no errors or warnings
- [ ] `go build ./...` compiles successfully (including `internal/store/`)
- [ ] `internal/store/` contains `db.go`, `models.go`, and one `*.sql.go` per query file (`tenants.sql.go`, `users.sql.go`, `jobs.sql.go`, `line_items.sql.go`)
- [ ] Auth middleware calls `q.UpsertTenant` and `q.UpsertUser` and attaches the results to request context
- [ ] A request with a valid Clerk JWT results in a tenant and user row being inserted (or updated) in the local DB
- [ ] Running `sqlc generate` a second time produces identical output (idempotent)
