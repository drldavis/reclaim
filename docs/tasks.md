# Reclaim — Implementation Tasks

> Ordered by dependency. Tasks within the same group can be done in parallel.

---

## 1. Local Dev Environment

**Set up Docker Compose for local development**

Configure a `docker-compose.yml` at the repo root that brings up:
- PostgreSQL (latest stable, mapped to port 5432)

Include a `.env.local.example` with all required environment variables stubbed out: `DATABASE_URL`, `CLERK_SECRET_KEY`, `CLERK_PUBLISHABLE_KEY`.

Add a `Makefile` with at minimum: `make dev` (starts Docker Compose + runs the API), `make migrate-up`, `make migrate-down`.

**Acceptance criteria:**
- `docker compose up` starts Postgres with no errors
- `make migrate-up` successfully runs migrations against the local DB
- A developer can clone the repo, copy `.env.local.example` to `.env.local`, fill in secrets, and have a running local environment

---

## 2. Railway Environments

**Provision Railway dev and prod environments**

Create two Railway environments: `dev` and `prod`. In each:
- Add a PostgreSQL managed plugin
- Create a Go API service (Docker deployment — Dockerfile to be added in task 3)

Set environment variables in Railway for each environment. The `dev` environment points at the dev Clerk instance. `prod` is isolated.

**Acceptance criteria:**
- Both environments exist in Railway with Postgres and API services
- Services have correct env vars set

---

## 3. Go API Scaffolding

**Initialize Go project structure, router, and Clerk JWT middleware**

Initialize the Go module (`go mod init`). Set up the project directory layout:

```
cmd/api/          # main.go — wires everything together, starts HTTP server
internal/
  auth/           # Clerk JWT validation, tenant/user resolution middleware
  handler/        # HTTP handlers (one file per resource group)
  service/        # Business logic layer (one file per domain)
  store/          # sqlc-generated DB access (added in task 5)
db/
  migrations/     # golang-migrate SQL files
  queries/        # sqlc query files
Dockerfile
```

Wire up an HTTP router (use `chi` or `net/http` ServeMux — pick one). Implement Clerk JWT middleware that:
1. Extracts the Bearer token from `Authorization` header
2. Validates it against Clerk's JWKS endpoint
3. Extracts `sub` (Clerk user ID) and `org_id` (Clerk org ID) from claims
4. Looks up or creates the `users` and `tenants` records (upsert on first request)
5. Attaches resolved `tenantID` and `userID` to the request context

Every route except health check is behind this middleware. No handler touches auth directly.

Also add:
- `GET /health` endpoint (returns 200, used by Railway)
- Structured JSON logging (use `log/slog` from stdlib)
- Graceful shutdown on SIGTERM

Write a `Dockerfile` that produces a minimal production image (multi-stage build: build stage with Go toolchain, final stage with just the binary).

**Acceptance criteria:**
- `go build ./...` succeeds
- A request with a valid Clerk JWT reaches a handler with `tenantID` and `userID` in context
- A request with no or invalid JWT returns 401
- `GET /health` returns 200 with no auth required
- `docker build` produces a working image

---

## 4. Database Migrations

**Write and run the initial schema migration**

Create `db/migrations/000001_init.up.sql` and `000001_init.down.sql` using the schema from the tech spec. Include all four tables: `tenants`, `users`, `jobs`, `line_items`.

Note: The `jobs` table includes all currently known fields (insured name, address, claim info, etc.) even though some are TBD — these are additive and safe to include.

golang-migrate is the migration tool. Configure the API to auto-run migrations on startup in dev (via `migrate.Up()`). In prod, migrations run as a CI pre-deploy step (see task 7).

**Acceptance criteria:**
- `make migrate-up` applies the migration cleanly against a fresh local DB
- `make migrate-down` rolls it back cleanly
- All tables, indexes, and constraints match the schema in `tech_spec.md` Section 2
- Re-running `migrate-up` on an already-migrated DB is a no-op (not an error)

---

## 5. sqlc Setup

**Configure sqlc and generate typed Go DB access layer**

Add `sqlc.yaml` at the repo root. Configure it to point at `db/queries/` for query files and output generated code to `internal/store/`.

Write query files for all settled tables. At minimum:

- `tenants.sql` — upsert by `clerk_org_id`, get by ID
- `users.sql` — upsert by `clerk_user_id`, get by ID
- `jobs.sql` — insert, get by ID (with tenant scope), list by tenant (offset-based pagination: `limit` + `offset`)
- `line_items.sql` — insert, get by ID (with tenant scope), list by job ID, update quantities, delete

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

Run `sqlc generate` and verify the output compiles. Wire the generated `*store.Queries` into the handler layer via the API's dependency injection setup.

**Acceptance criteria:**
- `sqlc generate` runs without errors
- Generated code compiles with `go build ./...`
- Auth middleware successfully uses store methods to upsert tenant and user on first request

---

## 6. Line Items API

**Implement line item endpoints**

Implement the four line item endpoints:

- `GET /jobs/{id}/line-items` — list all line items for a job, scoped to the tenant
- `POST /jobs/{id}/line-items` — create a line item with `item_name` and initial `quantities`
- `PATCH /line-items/{id}` — update `quantities` (shallow JSONB merge — existing keys not in the payload are preserved)
- `DELETE /line-items/{id}` — delete a line item

**Service layer:**
- Validates that the job belongs to the tenant before inserting
- Returns `ErrNotFound` if a line item does not exist or belongs to a different tenant
- `item_name` must be non-empty (validate at the handler or service layer)
- Quantity strings are free-form (no validation beyond non-empty)

**Handler layer:**
- Maps `ErrNotFound` → 404
- Maps validation errors → 400
- All other errors → 500

**Error mapping:**
| Service error | HTTP status |
|---|---|
| `ErrNotFound` | 404 |
| validation error | 400 |
| any other error | 500 |

**Acceptance criteria:**
- `GET /jobs/{id}/line-items` returns an array of line items for the job; returns `[]` (not null) when none exist
- `POST /jobs/{id}/line-items` with a valid body creates a row and returns 201
- `POST /jobs/{id}/line-items` for a job belonging to a different tenant returns 404
- `PATCH /line-items/{id}` with a partial `quantities` map merges correctly — existing room entries not in the payload are preserved
- `DELETE /line-items/{id}` returns 204 and removes the row
- `DELETE /line-items/{id}` for a line item belonging to a different tenant returns 404
- `POST /jobs/{id}/line-items` with an empty `item_name` returns 400

---

## 7. CI/CD (GitHub Actions)

**Set up GitHub Actions workflows for testing and deployment**

Create two workflow files:

**`ci.yml`** — triggers on PR open and push to any branch:
- `go test ./...`
- `go vet ./...`
- `golangci-lint run`
- Mobile: `npx expo lint` and any unit tests

**`deploy.yml`** — triggers on merge to `main`:
- Run golang-migrate against prod DB (using `DATABASE_URL` from Railway secrets)
- Deploy Go API to Railway prod using Railway CLI

Store the Railway token as a GitHub Actions secret.

**Acceptance criteria:**
- CI runs on every PR and fails on test or lint errors
- Merging to `main` automatically deploys the API to prod after running migrations
- A failed migration step blocks the deploy step (migration runs first, deploy only if migrations succeed)

---

## 8. Mobile App Scaffolding

**Initialize Expo project with auth, navigation, and state management**

Initialize an Expo managed workflow project. Set up:

**Auth:**
- Install and configure `@clerk/clerk-expo`
- Implement the auth layout guard in `app/(app)/_layout.tsx` — redirect unauthenticated users to `/(auth)/sign-in`
- Build the sign-in screen (`app/(auth)/sign-in.tsx`) using Clerk's `useSignIn` hook

**Navigation (Expo Router file-based routing):**
- Scaffold all route files from the structure in tech spec Section 6 as placeholder screens (each renders its route name as text for now)
- Ensure the layout hierarchy is correct: auth guard wraps all `(app)` routes

File structure:
```
app/
├── (auth)/
│   └── sign-in.tsx
└── (app)/
    ├── _layout.tsx
    ├── index.tsx                 # Jobs list
    └── jobs/
        ├── new.tsx               # Create job form (includes room + item selection)
        └── [id]/
            ├── index.tsx         # Job detail (rooms list)
            ├── edit.tsx          # Edit job fields
            └── rooms/
                └── [roomId].tsx  # Room view (items + inline quantity editing)
```

**State management:**
- Install TanStack Query (`@tanstack/react-query`) and set up `QueryClient` in the root layout
- Install Zustand and create an initial store for UI state (modal visibility, multi-step form progress)
- Install React Hook Form (`react-hook-form`) — no forms yet, just ensure it's available

**API client:**
- Create a typed API client module (`lib/api.ts`) that attaches the Clerk JWT to every request. All TanStack Query hooks will use this client.

**Acceptance criteria:**
- Unauthenticated users land on sign-in; authenticated users land on the jobs list
- Sign-in and sign-out work via Clerk
- All route files exist and are navigable without crashes
- A test TanStack Query call (e.g., `GET /health`) succeeds with the JWT attached
