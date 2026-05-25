# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Planning Docs

| Question | Where to look |
|---|---|
| What is this app? | `docs/planning/OVERVIEW.md` |
| What's the stack / schema / API / infra? | `docs/planning/tech_spec.md` |
| What are the user flows? | `docs/planning/user_flows.md` |
| What does each screen look like? | `docs/planning/mobile-interface-design.md` |
| Who are the competitors? | `docs/planning/market-landscape.md` |

## Commands

### Backend (Go API)

```bash
make dev              # run API locally (go run ./cmd/api); auto-migrates in dev
make docker-up        # start local Postgres + Gotenberg via Docker Compose
make docker-down      # stop local services
make migrate-up       # apply all pending migrations
make migrate-down     # roll back one migration
make build            # go build ./...
make docker-build     # build multi-stage Docker image

go vet ./...          # static analysis
go test ./...         # run all unit tests

# Integration tests (spins up Postgres via testcontainers — needs Docker)
go test -tags=integration -v -count=1 -timeout=120s ./internal/integration/...

# In this remote environment, start the Docker daemon first if it isn't running:
dockerd --host=unix:///var/run/docker.sock &>/tmp/dockerd.log &
# If postgres:17-alpine isn't cached, pull via the Google mirror (avoids Docker Hub rate limits):
docker pull mirror.gcr.io/library/postgres:17-alpine
docker tag mirror.gcr.io/library/postgres:17-alpine postgres:17-alpine
```

### Mobile (React Native/Expo)

```bash
cd mobile
npm start             # start Expo dev server
npm run ios           # build for iOS simulator
npm run android       # build for Android emulator
npx expo lint         # run ESLint
npm run storybook     # Storybook with dev client
```

### Screenshot Verification (Mobile)

After making UI changes, verify them by taking screenshots of the running simulator. Use this to compare against the design in `docs/planning/mobile-interface-design.md`.

```bash
cd mobile
npm run screenshot <screen>          # single screen
npm run screenshot:flow <flow>        # multi-step journey
npm run screenshot:all                # every screen
```

**Screens:** `sign-in`, `jobs`, `job-new`, `job-detail`, `job-edit`, `room-new`, `room-detail`

**Flows:** `jobs` (list → detail → edit), `room` (detail → new room → room detail)

Dynamic screens (`job-detail`, `job-edit`, `room-new`, `room-detail`) auto-resolve IDs from Postgres. Pass flags to override:

```bash
npm run screenshot -- job-detail --id <uuid>
npm run screenshot -- room-detail --id <uuid> --room-id <uuid>
```

Screenshots are saved to `mobile/screenshots/` (gitignored, ephemeral). Read them with the Read tool.

**Prerequisites:** Simulator must be running (`npm run ios`) and signed in. Postgres must be running (`make docker-up`) for auto ID resolution.

## Architecture

### System Overview

```
Mobile (React Native/Expo + Expo Router)
  ↓ HTTPS/REST + Clerk JWT
Go REST API (Echo v4)
  ↓
PostgreSQL (sqlc for type-safe queries, golang-migrate for schema)
```

Deployed on Railway (API + managed Postgres). Docker multi-stage build in `Dockerfile`.

### Directory Structure

```
reclaim/
├── cmd/api/main.go           # API entry point; route registration, graceful shutdown
├── db/
│   ├── migrations/           # golang-migrate SQL files (up + down)
│   └── queries/              # Raw SQL files; input to sqlc generate
├── internal/
│   ├── handler/              # HTTP layer: parse requests, call service, map errors
│   ├── middleware/auth.go    # Clerk JWT validation + tenant/user upsert
│   ├── service/              # Business logic; typed errors in errors.go
│   └── store/                # sqlc-generated query functions + db.go pool wrapper
├── mobile/
│   ├── app/                  # Expo Router file-based routes
│   ├── components/ui/        # Design system components
│   ├── lib/
│   │   ├── api.ts            # Typed HTTP client (Clerk JWT injected)
│   │   ├── catalogItems.ts   # 83 hardcoded demolition catalog items
│   │   ├── hooks/            # TanStack Query hooks for all server state
│   │   └── store.ts          # Zustand: ephemeral UI state only
│   ├── designs/              # Reference PNGs for every screen
│   └── scripts/              # Screenshot automation (screenshot.mjs)
├── docs/planning/            # PRDs, design specs, user flows
├── .github/workflows/        # CI (ci.yml) + Deploy (deploy.yml)
├── Makefile
├── sqlc.yaml
└── Dockerfile
```

### Backend Layer Structure

**Handler → Service → Store** — strictly layered, no skipping.

- `internal/handler/` — parse requests, call service, map errors to HTTP status codes via `mapServiceError()`
- `internal/service/` — business logic and input validation; returns typed errors (`ErrNotFound`, `ErrValidation`) from `service/errors.go`
- `internal/store/` — sqlc-generated type-safe query functions; no raw SQL outside of `db/queries/*.sql`

Auth runs as Echo middleware in `internal/middleware/auth.go`: validates Clerk JWT, upserts tenant/user on first request, stores `tenantID` and `userID` in Echo context. Every store query is scoped by `tenant_id` — multi-tenancy is enforced at the data layer, not in business logic.

### API Routes

All routes under `/api/v1` require a valid Clerk JWT. Unprotected:

```
GET  /health
```

Protected:

```
GET    /api/v1/me
PATCH  /api/v1/me

GET    /api/v1/jobs
POST   /api/v1/jobs
GET    /api/v1/jobs/:id
PATCH  /api/v1/jobs/:id
DELETE /api/v1/jobs/:id

GET    /api/v1/jobs/:id/line-items
POST   /api/v1/jobs/:id/line-items
PATCH  /api/v1/line-items/:id
DELETE /api/v1/line-items/:id
```

### Backend Data Model

- `tenants` — Clerk `org_id`-backed; upserted on each authenticated request
- `users` — Clerk `user_id`-backed; upserted on each authenticated request; scoped to a tenant
- `jobs` — `insured_first_name`, `insured_last_name`, address, loss date, status (`active` / `completed` / `archived`); rooms stored as JSONB array `[{id, name}, ...]`
- `line_items` — item name; quantities as JSONB map `{"<room-id>": "<quantity>"}`. Job-level items use the sentinel key `"job"`.

To add a new query: write SQL in `db/queries/`, run `sqlc generate`, use the generated function in `internal/store/`.

**Partial update pattern** — for PATCH endpoints that update any subset of columns, use `COALESCE` + `sqlc.narg()`. sqlc generates nullable types for `narg` params; leave unset fields at zero value (`Valid: false`) and COALESCE preserves the existing DB value. Don't use this pattern if you need to explicitly set a column to NULL — write a separate query for that case.

```sql
-- name: UpdateFoo :one
UPDATE foos
SET
  col_a = COALESCE(sqlc.narg('col_a'), col_a),
  col_b = COALESCE(sqlc.narg('col_b'), col_b)
WHERE id = sqlc.arg('id')
RETURNING *;
```

### Mobile Structure

Expo Router file-based routing under `mobile/app/`:

```
app/
├── _layout.tsx               # Root layout: Clerk + TanStack Query + Theme providers
├── index.tsx                 # Root redirect (auth check → (auth) or (app))
├── (auth)/sign-in.tsx        # Unauthenticated entry point
└── (app)/
    ├── _layout.tsx           # Tab navigator (Jobs, Settings)
    ├── index.tsx             # Jobs list screen
    ├── settings.tsx
    └── jobs/
        ├── new.tsx
        └── [id]/
            ├── index.tsx     # Job detail
            ├── edit.tsx
            └── rooms/
                ├── new.tsx
                └── [roomId].tsx
```

**State management split:**
- TanStack Query (`lib/hooks/`) — all server state; query keys are `['jobs']`, `['job', id]`, `['job', id, 'line-items']`, `['me']`
- Zustand (`lib/store.ts`) — ephemeral UI state (modal/sheet visibility only)
- React Hook Form — form state in create/edit screens

**API client:** `useApiClient()` hook in `lib/api.ts` injects Clerk JWT into every fetch call. All API calls use typed generics `get<T>()`, `post<T>()`, `patch<T>()`, `del()`. A 401 response throws `AuthError`, which triggers app-wide sign-out in the root `_layout.tsx`.

**Catalog:** 83 hardcoded demolition items in `lib/catalogItems.ts`. Items 1–77 are room-scoped; 78–83 are job-level. No backend catalog management in MVP.

**Design system components** (`components/ui/`):
`Badge`, `Button`, `Card`, `Checkbox`, `DateInput`, `EmptyState`, `FAB`, `FieldRow`, `Input`, `ListItem`, `Separator`, `Sheet`, `StatusPill`, `Text`

Each has a `.stories.tsx` file for Storybook validation. Check these before creating new components — prefer extending existing ones. Do not create new inline components without checking first unless they are very small and self-contained.

### Environment Variables

Copy `.env.local.example` to `.env.local` for local dev (loaded automatically by `make` and `make dev`):

```
POSTGRES_USER=reclaim
POSTGRES_PASSWORD=reclaim
POSTGRES_DB=reclaim
DATABASE_URL=postgres://reclaim:reclaim@localhost:5432/reclaim?sslmode=disable
GOTENBERG_URL=http://localhost:3000
CLERK_SECRET_KEY=
CLERK_PUBLISHABLE_KEY=
R2_ACCOUNT_ID=
R2_ACCESS_KEY_ID=
R2_SECRET_ACCESS_KEY=
R2_BUCKET_NAME=
```

Mobile env (`mobile/.env.local`, copy from `mobile/.env.local.example`):

```
EXPO_PUBLIC_CLERK_PUBLISHABLE_KEY=pk_test_...
EXPO_PUBLIC_API_URL=http://localhost:8080
```

### CI/CD

- **CI** (`.github/workflows/ci.yml`) — Go tests + vet + golangci-lint + mobile lint, runs on all branches/PRs
- **Deploy** (`.github/workflows/deploy.yml`) — triggers on merge to `main`; runs migrations against `PROD_DATABASE_URL`, then deploys to Railway via CLI (`railway up --service reclaim`)
