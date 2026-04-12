# Plan: Task 2 — Railway Environments

## Context
This task is entirely manual infrastructure provisioning — no code is written. The goal is to have two Railway environments (`dev` and `prod`) each running Postgres and the Go API service before task 3 lands. The API service will fail to deploy until task 3 provides a Dockerfile; that's expected.

---

## Prerequisites (complete before Railway setup)

### 1. Clerk
1. Create an account and new application at clerk.com — name it `reclaim`
2. In the **Development** instance, copy:
   - `CLERK_PUBLISHABLE_KEY` (`pk_test_...`)
   - `CLERK_SECRET_KEY` (`sk_test_...`)
3. In the **Production** instance, copy:
   - `CLERK_PUBLISHABLE_KEY` (`pk_live_...`)
   - `CLERK_SECRET_KEY` (`sk_live_...`)

---

## Railway Setup

### 1. Project + Environments
1. New Project → name it `reclaim`
2. Project Settings → Environments → rename the default environment to `dev`
3. Create a second environment named `prod`

### 2. Services (repeat in both `dev` and `prod`)

**PostgreSQL:**
- **+ New** → Database → PostgreSQL
- Railway auto-injects `DATABASE_URL` — do not add it manually

**API Service:**
- **+ New** → GitHub Repo → select this repo
- Service settings → General → rename the service to `api` (the deploy command in task 8 uses `railway up --service api`)
- Service settings → Build → set Dockerfile path to `Dockerfile` (repo root)
- Expected: deploy fails until task 3 lands — this is fine

### 3. Environment Variables
Set these on the **API service** in each environment (Variables tab):

| Variable | `dev` | `prod` |
|---|---|---|
| `CLERK_SECRET_KEY` | `sk_test_...` | `sk_live_...` |
| `CLERK_PUBLISHABLE_KEY` | `pk_test_...` | `pk_live_...` |
| `APP_ENV` | _(omit)_ | `production` |

`DATABASE_URL` is injected automatically — skip it here.

`APP_ENV=production` tells the API to skip auto-migration at startup in prod. Prod migrations run as a CI pre-deploy step (task 8) — the API must never run them itself there. In dev, omitting `APP_ENV` means the API auto-migrates on startup as intended.

---

## Verification
- [ ] Both environments exist in Railway with 2 services each (Postgres, API)
- [ ] API service has Dockerfile build configured (failing deploy is expected for now)
- [ ] All env vars set on the API service in both environments
- [ ] `APP_ENV=production` set on the prod API service (not dev)
- [ ] Both Clerk key pairs saved securely for use in `.env.local`
