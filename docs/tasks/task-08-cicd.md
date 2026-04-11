# Plan: Task 8 — CI/CD (GitHub Actions)

## Context
The repo has a working Go API and Expo mobile app. This task introduces two GitHub Actions workflows to automate quality gates and deployment. `ci.yml` runs on every PR and branch push to catch test and lint failures early. `deploy.yml` runs on merge to `main` and handles the full prod deployment sequence: run migrations against the prod DB, then deploy the Go API to Railway.

Migrations must complete successfully before the API deploy begins — if migrations fail, the deploy step is skipped. This matches the gate described in task 4, where prod migrations are CI-driven rather than startup-driven.

Mobile distribution is handled via Expo Go / development builds for MVP. App store publishing is out of scope.

---

## GitHub Actions Secrets to Configure

Before the workflows can run, add the following secrets in the GitHub repo under **Settings → Secrets and variables → Actions**:

| Secret name | Value |
|---|---|
| `RAILWAY_TOKEN` | Railway API token (Railway dashboard → Account Settings → Tokens) |
| `PROD_DATABASE_URL` | Postgres connection string for the prod Railway environment |

`PROD_DATABASE_URL` is the same value Railway injects as `DATABASE_URL` into the API service — copy it from the Railway prod environment's Postgres service variables tab.

---

## Files to Create

### `.github/workflows/ci.yml`

Triggers on every push to any branch and on pull request open/synchronize. Runs Go tests, vet, and lint; then Expo lint and mobile unit tests.

```yaml
name: CI

on:
  push:
    branches: ["**"]
  pull_request:

jobs:
  go:
    name: Go — test & lint
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: "1.23"

      - name: go test
        run: go test ./...

      - name: go vet
        run: go vet ./...

      - name: golangci-lint
        uses: golangci/golangci-lint-action@v6

  mobile:
    name: Mobile — lint & test
    runs-on: ubuntu-latest
    defaults:
      run:
        working-directory: mobile
    steps:
      - uses: actions/checkout@v4

      - name: Set up Node
        uses: actions/setup-node@v4
        with:
          node-version: "20"
          cache: "npm"
          cache-dependency-path: mobile/package-lock.json

      - name: Install dependencies
        run: npm ci

      - name: Expo lint
        run: npx expo lint

      - name: Unit tests
        run: npm test --if-present
```

Notes:
- `golangci-lint-action@v6` handles its own installation and caching — no manual install step needed.
- `npm test --if-present` is a no-op if no `test` script is defined in `mobile/package.json`, so this is safe before unit tests are written.
- `defaults.run.working-directory: mobile` scopes all `run` steps in the `mobile` job to the `mobile/` subdirectory.

---

### `.github/workflows/deploy.yml`

Triggers on push to `main` (i.e., after a PR merges). Runs migrations first; deploy only proceeds if migrations succeed.

```yaml
name: Deploy

on:
  push:
    branches:
      - main

jobs:
  deploy:
    name: Migrate + Deploy API
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: "1.23"

      - name: Install golang-migrate CLI
        run: |
          go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

      - name: Run migrations
        env:
          DATABASE_URL: ${{ secrets.PROD_DATABASE_URL }}
        run: migrate -path db/migrations -database "$DATABASE_URL" up

      - name: Install Railway CLI
        run: npm install -g @railway/cli

      - name: Deploy API to Railway
        env:
          RAILWAY_TOKEN: ${{ secrets.RAILWAY_TOKEN }}
        run: railway up --service api
```

Notes:
- The migrate step must succeed before the Railway deploy step runs — if `migrate` exits non-zero, GitHub Actions halts the job and the deploy step never executes. This satisfies the "failed migration blocks deploy" requirement without any explicit `needs:` coordination.
- `railway up --service api` deploys the service named `api` in whichever Railway project is associated with `RAILWAY_TOKEN`. Ensure the token is scoped to the correct project in Railway's token settings.

---

## Verification
- [ ] Push a branch with a deliberate test failure — `ci.yml` fails on the `go test` step and the PR is blocked
- [ ] Push a branch with a lint error — `ci.yml` fails on the `golangci-lint` step
- [ ] Push a clean branch — both `go` and `mobile` CI jobs pass
- [ ] Merge to `main` — `deploy.yml` runs; confirm the migrate step logs output from golang-migrate
- [ ] Confirm the Railway prod API service shows a new deployment after a successful `deploy.yml` run
- [ ] Introduce a bad migration (syntax error) on a test branch, merge to main, and confirm `deploy.yml` fails at the migrate step and the deploy step never starts
- [ ] Both secrets (`RAILWAY_TOKEN`, `PROD_DATABASE_URL`) are present under repo Settings → Secrets
