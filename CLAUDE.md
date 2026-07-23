# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Working Conventions

- When planning a task, let me know if there is anything you need me to do before you can start. For example, if you need me to install a tool, set up an environment, or provide more information, just ask.
- Don't tell me to do something unless you can't reasonably do it yourself. For example, don't say "add this code snippet", just do it yourself unless you need to check with me first.
- Do not create inline components without checking with me first unless they are very small and self-contained. For example, if you want to create a new button component, check with me first to make sure it fits with the overall design system and doesn't duplicate existing components.
- Run every `gh` command outside the sandbox. Sandboxed GitHub CLI commands may not have access to the host credential store or network and can falsely report that authentication is invalid. Never ask the user to reauthenticate based on a sandboxed `gh` result.

## Code Quality, Readability, and Style

The canonical standards and review workflow live in `.agents/skills/readability-review/SKILL.md`. For every nontrivial code change, read and run that skill once before handing the completed work back to the user. Do not rerun it solely for a commit or push.

At a high level, design interfaces from the caller inward, use one precise term and representation for each concept, separate transport from state transitions and presentation, preserve stable identity, and keep secondary failures from rewriting the truth of successful primary operations.

## Logging in for testing

Use the following credentials if you ever need to login to the dev app:

email: claude_clerk_test@test.com

password: REMOVED_TEST_PASSWORD

## Planning Docs

| Question                                 | Where to look                              |
| ---------------------------------------- | ------------------------------------------ |
| What is this app?                        | `docs/planning/OVERVIEW.md`                |
| What's the stack / schema / API / infra? | `docs/planning/tech_spec.md`               |
| What are the user flows?                 | `docs/planning/user_flows.md`              |
| What does each screen look like?         | `docs/planning/mobile-interface-design.md` |
| Who are the competitors?                 | `docs/planning/market-landscape.md`        |

## Commands

### Backend (Go API)

```bash
make dev              # run API locally (go run ./cmd/api); auto-migrates in dev
make ai-dev            # same as `make dev`, tethered to the current worktree (`wt step tether`) so it's auto-killed if the worktree is removed — use this instead of `make dev` when starting the API yourself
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

If Dallin is running the backend himself, the API logs are written to `/tmp/reclaim-api.log`.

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

After making UI changes, always take a screenshot to verify the change before reporting it as done. Use this to compare against the design in `docs/planning/mobile-interface-design.md`.

**Prefer `xcrun simctl io <UDID> screenshot <path>.png`** (then Read the file) for everyday captures — it is per-device and instant. Use the Maestro CLI (`drive-ui` command) when you need to navigate to the screen first. Use the `npm run screenshot` scripts below when you need deterministic, consistently-framed captures for pixel comparison against `designs/*.png` (the `verify-ui`/`match-design` workflows).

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

### Interactive UI Driving (Maestro)

To make the app *do* something — tap a button, fill a form, verify navigation — use the Maestro CLI via the `drive-ui` command (`.claude/commands/drive-ui.md`); always pass `--device <UDID>`. Requires the `maestro` CLI on PATH (`brew install mobile-dev-inc/tap/maestro`, validated against 2.6.1). Do NOT re-add the Maestro MCP server: it holds a single driver session bound to one device and ignores `device_id`, silently driving the wrong simulator when several are booted (see `drive-ui.md` for details). The `npm run screenshot` scripts remain the tool for deterministic design comparison against `designs/*.png`.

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
│   │   ├── catalogItems.ts   # 84 hardcoded demolition catalog items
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
PUT    /api/v1/line-items/:id/values/:roomId
DELETE /api/v1/line-items/:id
```

### Backend Data Model

- `tenants` — Clerk `org_id`-backed; upserted on each authenticated request
- `users` — Clerk `user_id`-backed; upserted on each authenticated request; scoped to a tenant
- `jobs` — `insured_first_name`, `insured_last_name`, address, loss date, status (`active` / `completed` / `archived`); rooms stored as JSONB array `[{id, name}, ...]`
- `line_items` — item name; `item_data` as JSONB map `{"<room-id>": {"count": "<qty>", "booleans": {"<name>": bool}, "selections": {"<group>": "<choice>"}}}`. Job-level items use the sentinel key `"job"`. The mobile client defines the value shape (see `mobile/lib/hooks/useRoomView.ts`); the value PUT endpoint validates that complete shape before replacing one room key.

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

- TanStack Query (`lib/hooks/`) — all server state; query keys are `['jobs']`, `['jobs', id]`, `['jobs', id, 'line-items']`
- Local component state / `useRef` — ephemeral UI state
- React Hook Form — form state in create/edit screens

**API client:** `useApiClient()` hook in `lib/api.ts` injects Clerk JWT into every fetch call. All API calls use typed generics `get<T>()`, `post<T>()`, `patch<T>()`, `del()`. A 401 response throws `AuthError`, which triggers app-wide sign-out in the root `_layout.tsx`.

**Catalog:** 84 hardcoded demolition items in `lib/catalogItems.ts`, transcribed from the paper demo sheet (`docs/images/demo_sheet.png`). Each item defines its unit (SF/LF/HR), boolean flags (every item has After Hours), and pick-one selection groups. Room-scoped vs job-level via `isJobLevel`. No backend catalog management in MVP.

See `mobile/CLAUDE.md` for mobile-specific architecture detail (provider/auth gating, design system, screenshot tooling).

### CI/CD

- **CI** (`.github/workflows/ci.yml`) — Go tests + vet + golangci-lint + mobile lint, runs on all branches/PRs
- **Deploy** (`.github/workflows/deploy.yml`) — triggers on merge to `main`; runs migrations against `PROD_DATABASE_URL`, then deploys to Railway via CLI (`railway up --service reclaim`)
