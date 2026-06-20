# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

### Backend (Go API)

```bash
make dev              # run API locally (go run ./cmd/api)
make docker-up        # start local Postgres via Docker Compose
make docker-down      # stop local Postgres
make migrate-up       # apply all pending migrations
make migrate-down     # roll back one migration

go build ./...        # build all packages
go vet ./...          # static analysis
go test ./...         # run all unit tests

# Integration tests (spins up Postgres via testcontainers — needs Docker)
go test -tags=integration -v -count=1 -timeout=120s ./internal/integration/...
```

### Mobile (React Native/Expo)

```bash
cd mobile
npm start             # start Expo dev server
npm run ios           # build for iOS simulator
npx expo lint         # run ESLint
npm run storybook     # Storybook with dev client
```

### Screenshot Verification (Mobile)

After making UI changes, always take a screenshot to verify the change before reporting it as done. Use this to compare against the design in `docs/planning/mobile-interface-design.md`.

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

### Backend Layer Structure

**Handler → Service → Store** — strictly layered, no skipping.

- `internal/handler/` — parse requests, call service, map errors to HTTP status codes via `mapServiceError()`
- `internal/service/` — business logic and input validation; returns typed errors (`ErrNotFound`, `ErrValidation`) from `service/errors.go`
- `internal/store/` — sqlc-generated type-safe query functions; no raw SQL outside of `db/queries/*.sql`

Auth runs as Echo middleware in `internal/middleware/auth.go`: validates Clerk JWT, upserts tenant/user on first request, stores `tenantID` and `userID` in Echo context. Every store query is scoped by `tenant_id` — multi-tenancy is enforced at the data layer, not in business logic.

### Backend Data Model

- `jobs` — insured name, address, loss date, rooms stored as JSONB array `[{id, name}, ...]`
- `line_items` — item name, quantities as JSONB map `{"<room-id>": "<quantity>"}`. Job-level items use the sentinel key `"job"`.
- `tenants` / `users` — Clerk `org_id` / `user_id` backed; upserted on each authenticated request.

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
- `(auth)/sign-in.tsx` — unauthenticated entry point
- `(app)/` — auth-guarded; root layout in `_layout.tsx` handles Clerk + TanStack Query setup
- `(app)/jobs/[id]/rooms/[roomId].tsx` — deepest nested route pattern

**State management split:**
- TanStack Query (`lib/hooks/`) — all server state; query keys are `['jobs']`, `['job', id]`, `['job', id, 'line-items']`
- Local component state / `useRef` — ephemeral UI state
- React Hook Form — form state in create/edit screens

**API client:** `useApiClient()` hook in `lib/api.ts` injects Clerk JWT into every fetch call. All API calls use typed generics `get<T>()`, `post<T>()`, `patch<T>()`, `del()`.

**Catalog:** 83 hardcoded demolition items in `lib/catalogItems.ts`. Items 1–77 are room-scoped; 78–83 are job-level. No backend catalog management in MVP.

See `mobile/CLAUDE.md` for mobile-specific architecture detail (provider/auth gating, design system, screenshot tooling).

### CI/CD

- **CI** (`.github/workflows/ci.yml`) — Go tests + vet + golangci-lint + mobile lint, runs on all branches/PRs
- **Deploy** (`.github/workflows/deploy.yml`) — triggers on merge to `main`; runs migrations then deploys to Railway via CLI
