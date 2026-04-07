# Reclaim — Implementation Tasks

> Ordered by dependency. Tasks within the same group can be done in parallel.

---

## 1. Local Dev Environment

**Set up Docker Compose for local development**

Configure a `docker-compose.yml` at the repo root that brings up:
- PostgreSQL (latest stable, mapped to port 5432)
- Gotenberg (mapped to an internal port only — not exposed externally)

Include a `.env.local.example` with all required environment variables stubbed out: `DATABASE_URL`, `CLERK_SECRET_KEY`, `CLERK_PUBLISHABLE_KEY`, `R2_ACCOUNT_ID`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, `R2_BUCKET_NAME`, `GOTENBERG_URL`.

Add a `Makefile` with at minimum: `make dev` (starts Docker Compose + runs the API), `make migrate-up`, `make migrate-down`.

**Acceptance criteria:**
- `docker compose up` starts Postgres and Gotenberg with no errors
- `make migrate-up` successfully runs migrations against the local DB
- A developer can clone the repo, copy `.env.local.example` to `.env.local`, fill in secrets, and have a running local environment

---

## 2. Railway Environments

**Provision Railway dev and prod environments**

Create two Railway environments: `dev` and `prod`. In each:
- Add a PostgreSQL managed plugin
- Create a Go API service (Docker deployment — Dockerfile to be added in task 3)
- Create a Gotenberg service using the `gotenberg/gotenberg` Docker image, configured with no public port (internal only)

Set environment variables in Railway for each environment. The `dev` environment points at the dev Clerk instance and dev R2 bucket. `prod` is isolated.

**Acceptance criteria:**
- Both environments exist in Railway with Postgres, API, and Gotenberg services
- Services have correct env vars set
- Gotenberg is not reachable via a public URL in either environment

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
  templates/      # HTML templates for PDF generation (added in task 8)
  pdf/            # Gotenberg client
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

Create `db/migrations/000001_init.up.sql` and `000001_init.down.sql` using the schema from the tech spec. Include all six tables: `tenants`, `users`, `jobs`, `tasks`, `photos`, `documents`, `submission_packets`.

Note: The `jobs` table includes all currently known fields (insured name, address, claim info, etc.) even though some are TBD — these are additive and safe to include. The `tasks.task_type` column is `TEXT NOT NULL` for now; the enum values will be defined when Q2/Q3 are resolved.

golang-migrate is the migration tool. Configure the API to auto-run migrations on startup in dev (via `migrate.Up()`). In prod, migrations run as a CI pre-deploy step (see task 9).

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
- `tasks.sql` — insert, get by ID, list by job ID, update, set sign-off fields
- `photos.sql` — insert (unconfirmed), confirm, delete, list by task ID
- `documents.sql` — insert, get by ID, list by job ID, update data
- `submission_packets.sql` — insert, get by ID

Run `sqlc generate` and verify the output compiles. Wire the generated `*store.Queries` into the handler layer via the API's dependency injection setup.

**Acceptance criteria:**
- `sqlc generate` runs without errors
- Generated code compiles with `go build ./...`
- Auth middleware successfully uses store methods to upsert tenant and user on first request

---

## 6. R2 Integration — Presigned URLs and Photo Flow

**Implement photo upload and confirm endpoints**

Set up the Cloudflare R2 client using the AWS SDK v2 (R2 is S3-compatible). Configure it from environment variables (`R2_ACCOUNT_ID`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, `R2_BUCKET_NAME`).

Implement the two-step photo upload flow (see tech spec Section 4b):

1. `POST /tasks/{id}/photos` — inserts a `photos` row with `confirmed=false`, generates a presigned PUT URL for the R2 object key, returns `{ photo_id, upload_url }`. Object key format: `photos/{tenant_id}/{task_id}/{photo_id}`.
2. `POST /photos/{id}/confirm` — sets `confirmed=true` on the photo row. Returns 404 if the photo doesn't belong to the requesting tenant's job.
3. `DELETE /photos/{id}` — deletes the photo row and the R2 object. Returns 403 if the parent task is signed off.

Only confirmed photos are returned in task detail responses and included in packet generation.

**Acceptance criteria:**
- Full upload flow works end-to-end: request presigned URL → PUT binary to R2 → confirm → photo appears in task detail
- Unconfirmed photos are excluded from task detail
- Deleting a photo removes both the DB row and the R2 object
- Attempting to delete a photo on a signed-off task returns 403

---

## 7. Document Type Definitions

**Define Go types for document JSONB schemas and implement document endpoints**

Define Go structs for each document type's `data` JSONB field (see tech spec Section 5): `DailyLogData`, `DemoSheetData`, `MoisturePointData`, `EquipmentLogData`. These are used for validation on write and serialization on read.

Implement document endpoints:
- `POST /jobs/{id}/documents` — creates a document of a given `doc_type` with initial `data`. Validates `doc_type` is one of the four known values.
- `GET /jobs/{id}/documents` — lists documents for a job.
- `GET /documents/{id}` — returns document detail.
- `PATCH /documents/{id}` — updates `data`. Accepts a partial payload (merge, not replace).

Documents remain editable until a submission packet is generated (locking post-packet is post-MVP).

**Acceptance criteria:**
- All four CRUD operations work for each document type
- An unknown `doc_type` on create returns 400
- Partial `PATCH` updates merge correctly — existing fields not in the payload are preserved

---

## 8. PDF Templates and Gotenberg Integration

**Build HTML templates and wire up packet generation**

Create HTML templates in `internal/templates/` using Go's `html/template` package, embedded into the binary via `//go:embed`. One template per document type plus cover page and task photos:

- `cover_page.html` — job-level info (insured name, address, claim info, date of loss, etc.)
- `daily_log.html` — rendered from `DailyLogData`
- `demo_sheet.html` — rendered from `DemoSheetData` with room columns from `jobs.rooms`
- `moisture_point.html` — rendered from `MoisturePointData`
- `equipment_log.html` — rendered from `EquipmentLogData`
- `task_photos.html` — one section per task, with task details and photo images embedded (fetched from R2 presigned read URLs at render time)

Build a Gotenberg client in `internal/pdf/` that accepts rendered HTML (all sections concatenated with page-break CSS between them) and returns PDF bytes.

Implement packet generation:
- `POST /jobs/{id}/generate-packet` — queries the full job (job record, all tasks, confirmed photos, all documents), renders all templates, POSTs to Gotenberg, stores the resulting PDF in R2 under `packets/{tenant_id}/{job_id}/{packet_id}.pdf`, inserts a `submission_packets` row, returns the packet ID. Synchronous for MVP (no queue).
- `GET /packets/{id}` — returns packet status and a presigned read URL for the PDF.

If unsigned tasks exist at generation time, include a warning in the response but do not block (per Q8 suggestion).

**Acceptance criteria:**
- `POST /jobs/{id}/generate-packet` returns a packet ID and the PDF is retrievable via the presigned URL
- The generated PDF contains all expected sections in the correct order
- Jobs with unsigned tasks generate successfully with a `warnings` field in the response
- Gotenberg errors are surfaced as 502 (not 500) so they're distinguishable from API bugs

---

## 9. CI/CD (GitHub Actions)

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

## 10. Mobile App Scaffolding

**Initialize Expo project with auth, navigation, and state management**

Initialize an Expo managed workflow project. Set up:

**Auth:**
- Install and configure `@clerk/clerk-expo`
- Implement the auth layout guard in `app/(app)/_layout.tsx` — redirect unauthenticated users to `/(auth)/sign-in`
- Build the sign-in screen (`app/(auth)/sign-in.tsx`) using Clerk's `useSignIn` hook

**Navigation (Expo Router file-based routing):**
- Scaffold all route files from the structure in tech spec Section 6 as placeholder screens (each renders its route name as text for now)
- Ensure the layout hierarchy is correct: auth guard wraps all `(app)` routes

**State management:**
- Install TanStack Query (`@tanstack/react-query`) and set up `QueryClient` in the root layout
- Install Zustand and create an initial store for UI state (camera flow state, modal visibility)
- Install React Hook Form (`react-hook-form`) — no forms yet, just ensure it's available

**API client:**
- Create a typed API client module (`lib/api.ts`) that attaches the Clerk JWT to every request. All TanStack Query hooks will use this client.

**Acceptance criteria:**
- Unauthenticated users land on sign-in; authenticated users land on the jobs list
- Sign-in and sign-out work via Clerk
- All route files exist and are navigable without crashes
- A test TanStack Query call (e.g., `GET /health`) succeeds with the JWT attached
