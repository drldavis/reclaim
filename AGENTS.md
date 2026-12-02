# AGENTS.md

This file provides guidance to Codex (Codex.ai/code) when working with code in this repository.

## Working Conventions

- When planning a task, let me know if there is anything you need me to do before you can start. For example, if you need me to install a tool, set up an environment, or provide more information, just ask.
- Don't tell me to do something unless you can't reasonably do it yourself. For example, don't say "add this code snippet", just do it yourself unless you need to check with me first.
- Do not create inline components without checking with me first unless they are very small and self-contained. For example, if you want to create a new button component, check with me first to make sure it fits with the overall design system and doesn't duplicate existing components.
- Run every `gh` command outside the sandbox. Sandboxed GitHub CLI commands may not have access to the host credential store or network and can falsely report that authentication is invalid. Never ask the user to reauthenticate based on a sandboxed `gh` result.

## Code Quality, Readability, and Style

For every substantial code change, run the `implementation-reviewer` agent directly in a fresh context before handing the completed work back to the user. Do not use the `claude-handoff` skill. Give the reviewer the exact review scope, the relevant requirements and implementation plan, the diff and changed files, and the verification results. The review is read-only: assess its findings and resolve every material issue before reporting the work complete. If the resulting fixes are themselves substantial, request another cold review. Do not rerun a review solely because the work is being committed or pushed.

Do not run the `readability-review` skill automatically. Use it only when the user explicitly requests a readability review.

At a high level, design interfaces from the caller inward, use one precise term and representation for each concept, separate transport from state transitions and presentation, preserve stable identity, and keep secondary failures from rewriting the truth of successful primary operations.

## Testing Philosophy

Tests should build confidence in observable behavior, not mirror the implementation.

- Prefer black-box tests through the narrowest meaningful public interface. An internal refactor that preserves behavior should not require test changes.
- Derive test cases from requirements and expected functionality, not from the structure of the implementation.
- Assert on the result or state exposed through the public interface, not on which collaborators were called, how they were called, or what requests they received. An external call is still an implementation detail unless making that exact call is itself a product requirement.
- Use mocks, fakes, and test servers sparingly. A system boundary such as the network, clock, filesystem, database, or a third-party service makes a test double permissible, not automatically valuable. Use one to supply controlled inputs or failures when exercising meaningful behavior beyond that boundary, not merely to assert that wiring made the expected call.
- For thin adapters and wrappers whose behavior is primarily delegating or translating an external protocol, prefer a real integration test that verifies the resulting functionality when the risk justifies it. Otherwise, it is acceptable to leave straightforward wiring untested rather than reproduce the implementation in a mock-based test.
- Unit-test meaningful logic rather than boilerplate wiring. When logic is difficult to test, consider refactoring it into a focused pure function with explicit inputs and outputs when that produces a clearer design.
- Straightforward, low-risk code that is unlikely to contain meaningful bugs may not need a test. Use judgment based on risk and the confidence a test would add.
- Test coverage is not a project goal or an important success metric. Do not add low-value tests solely to increase a coverage percentage.

## Logging in for testing

Create a test user in your own Clerk development instance. Store `EMAIL` and
`PASSWORD` in the ignored `mobile/.env.development` file or supply them through
your shell. Never commit test-account credentials.

Before creating sign-in automation, reuse `mobile/maestro/sign-in.yaml` with these values supplied as its `EMAIL` and `PASSWORD` environment variables. Create a custom sign-in flow only after confirming the existing flow cannot cover the needed state, and explain the reason in the task update.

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
make ai-dev           # worktree-tethered API for agent/mobile testing; use this instead of make dev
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

When testing the mobile app from a worktree, start this worktree's backend with `make ai-dev` before starting the Expo server. Do not reuse another worktree's backend: `mobile/.env.development` and `.env.local` must point at the same local API port.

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

After making UI changes, always take a screenshot to verify the change before reporting it as done. Compare against the design in `docs/planning/mobile-interface-design.md`.

**Always capture with an explicit UDID:** `xcrun simctl io <UDID> screenshot <path>.png`, then Read the file. In this multi-worktree setup several simulators are booted at once, so a capture aimed at `booted` (or the frontmost Simulator window) can silently grab a different worktree's app. This worktree's simulator UDID and Metro port are in `mobile/.env.development` (`SIMULATOR_UDID`, `RCT_METRO_PORT`).

To reach a screen before capturing, deep-link to it:

```bash
xcrun simctl openurl <UDID> "reclaim:///jobs/<id>/rooms/<roomId>"   # confirm the "Open in Reclaim?" dialog
xcrun simctl io <UDID> screenshot /tmp/shot.png                     # then Read the file
```

For anything beyond a static capture — tapping, forms, multi-step navigation, dismissing the deep-link dialog — drive the app with the Maestro CLI (`maestro --device <UDID> …`); see the `drive-ui` skill.

**Prerequisites:** this worktree's stack up (`make ai-dev` → `cd mobile && npm run ai-start` → `npm run ai-build`) and the app signed in (credentials in root `CLAUDE.md`). A fresh worktree DB is empty — seed a job/room before there's anything to navigate to. Confirm the app is loading THIS worktree's bundle (dev-client launcher → the entry matching `RCT_METRO_PORT`) before trusting any capture.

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
│   └── scripts/              # Build/release helpers (launch-sim, release-ios)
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

**Request decoding** — default to Echo's `c.Bind()` for request bodies, consistent with existing handlers. Introduce custom JSON decoding or request wrappers only when a concrete API requirement cannot be expressed with `c.Bind()`; document that requirement in code and cover it with a focused test.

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

See `mobile/AGENTS.md` for mobile-specific architecture detail (provider/auth gating, design system, screenshot tooling).

### CI/CD

- **CI** (`.github/workflows/ci.yml`) — Go tests + vet + golangci-lint + mobile lint, runs on all branches/PRs
- **Deploy** (`.github/workflows/deploy.yml`) — triggers on merge to `main`; runs migrations against `PROD_DATABASE_URL`, then deploys to Railway via CLI (`railway up --service reclaim`)
