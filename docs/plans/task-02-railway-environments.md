# Plan: Task 2 — Railway Environments

## Context
This task is entirely manual infrastructure provisioning — no code is written. The goal is to have two Railway environments (`dev` and `prod`) each running Postgres, the Go API service, and Gotenberg before task 3 lands. The API service will fail to deploy until task 3 provides a Dockerfile; that's expected.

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

### 2. Cloudflare R2
1. In the Cloudflare dashboard → **R2 Object Storage**, create two buckets:
   - `reclaim-dev`
   - `reclaim-prod`
2. Go to **Manage R2 API Tokens** → create a token with **Object Read & Write** on both buckets
3. Copy:
   - `R2_ACCOUNT_ID` (Cloudflare account ID, top-right in dashboard)
   - `R2_ACCESS_KEY_ID`
   - `R2_SECRET_ACCESS_KEY`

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
- Service settings → Build → set Dockerfile path to `Dockerfile` (repo root)
- Expected: deploy fails until task 3 lands — this is fine

**Gotenberg:**
- **+ New** → Docker Image → `gotenberg/gotenberg:8`
- Networking → do NOT add a public domain
- Internal port: `3000`

### 3. Environment Variables
Set these on the **API service** in each environment (Variables tab):

| Variable | `dev` | `prod` |
|---|---|---|
| `CLERK_SECRET_KEY` | `sk_test_...` | `sk_live_...` |
| `CLERK_PUBLISHABLE_KEY` | `pk_test_...` | `pk_live_...` |
| `R2_ACCOUNT_ID` | Cloudflare account ID | same |
| `R2_ACCESS_KEY_ID` | R2 token key | same (or separate token) |
| `R2_SECRET_ACCESS_KEY` | R2 token secret | same (or separate) |
| `R2_BUCKET_NAME` | `reclaim-dev` | `reclaim-prod` |
| `GOTENBERG_URL` | `http://gotenberg.railway.internal:3000` | `http://gotenberg.railway.internal:3000` |

`DATABASE_URL` is injected automatically — skip it here.

---

## Verification
- [ ] Both environments exist in Railway with 3 services each (Postgres, API, Gotenberg)
- [ ] Gotenberg has no public domain in either environment
- [ ] API service has Dockerfile build configured (failing deploy is expected for now)
- [ ] All env vars set on the API service in both environments
- [ ] Both Clerk key pairs saved securely for use in `.env.local`
