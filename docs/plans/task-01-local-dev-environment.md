# Plan: Task 1 — Local Dev Environment

## Context
Reclaim is a greenfield Go + Expo project. The repo currently contains only a `docs/` directory. This task establishes the local development foundation: Docker Compose for Postgres and Gotenberg, a `.env.local.example` template, and a Makefile with standard dev commands. A minimal `cmd/api/main.go` placeholder is also created so `make dev` has a valid target (the real implementation comes in task 3).

---

## Files to Create

### `docker-compose.yml`
- `postgres:17-alpine` service
  - Port `5432:5432`
  - Named volume `reclaim_postgres_data` for persistence
  - Env vars: `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` (sourced from `.env.local`)
  - Healthcheck: `pg_isready`
- `gotenberg/gotenberg:8` service
  - Port `3000:3000` (exposed locally for manual testing; will be internal-only in Railway)
  - Flags: `--chromium-disable-routes`, `--api-timeout=60s`
- Shared network `reclaim`

### `.env.local.example`
```
# Postgres (Docker Compose)
POSTGRES_USER=reclaim
POSTGRES_PASSWORD=reclaim
POSTGRES_DB=reclaim

# API
DATABASE_URL=postgres://reclaim:reclaim@localhost:5432/reclaim?sslmode=disable
GOTENBERG_URL=http://localhost:3000

# Clerk
CLERK_SECRET_KEY=
CLERK_PUBLISHABLE_KEY=

# Cloudflare R2
R2_ACCOUNT_ID=
R2_ACCESS_KEY_ID=
R2_SECRET_ACCESS_KEY=
R2_BUCKET_NAME=
```

### `Makefile`
```makefile
include .env.local
export

.PHONY: dev migrate-up migrate-down db-up db-down

db-up:
	docker compose --env-file .env.local up -d

db-down:
	docker compose --env-file .env.local down

dev: db-up
	go run ./cmd/api

migrate-up:
	migrate -path db/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path db/migrations -database "$(DATABASE_URL)" down 1
```

Notes:
- `include .env.local` + `export` makes all vars available to shell commands in the Makefile (e.g., `DATABASE_URL` for migrate)
- `migrate` CLI must be installed: `brew install golang-migrate`
- `db/migrations/` directory created as a placeholder (empty, with a `.gitkeep`)

### `cmd/api/main.go`
Minimal placeholder so `go run ./cmd/api` compiles:
```go
package main

func main() {}
```

### `.gitignore`
Bootstrap a Go-appropriate `.gitignore`:
- `.env.local` (never commit secrets)
- Standard Go ignores: binaries, `vendor/`

---

## Verification
1. `cp .env.local.example .env.local` and fill in Postgres vars (already defaulted)
2. `docker compose --env-file .env.local up -d` — confirm Postgres and Gotenberg start cleanly
3. `make migrate-up` — will succeed (no migrations yet = no-op); once task 4 lands, re-run to validate
4. `make dev` — starts Docker + compiles placeholder binary (exits immediately, no error)
5. `docker compose --env-file .env.local down` — clean teardown
