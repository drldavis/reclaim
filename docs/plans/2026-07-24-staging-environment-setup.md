# Plan: Staging Environment Setup

**Goal:** Stand up a deployed **staging** environment that mirrors prod — its own
Railway service + Postgres + Gotenberg, its own Clerk instance, its own R2 bucket,
its own subdomain — fed by an automated deploy from a `staging` branch. This gives
us a place to smoke-test migrations and real end-to-end flows against real
infrastructure before anything reaches `main`/prod.

**Design principle:** staging is a *clone* of prod, differing only in credentials,
data, and domain — never in code paths. The one code change below exists precisely
to stop staging from behaving differently than prod at runtime.

Legend: **⚑ YOU** = requires Dallin (account/dashboard/secret access I don't have).
Everything else I can do in the repo.

---

## Overview of moving parts

| Layer | Prod today | Staging (new) |
|---|---|---|
| Railway env | `prod` | `staging` |
| API service | `reclaim` | `reclaim-staging` |
| Postgres | managed plugin | separate managed plugin |
| Gotenberg | sidecar | separate sidecar |
| Clerk | prod instance (`pk_live_…`) | dev/staging instance (`pk_test_…`) |
| R2 bucket | prod bucket | separate `-staging` bucket |
| Domain | `reclaim.construction` | `staging.reclaim.construction` (or Railway-generated) |
| Deploy trigger | merge to `main` | push to `staging` branch |
| GH environment | `prod` | `staging` |
| Mobile target | `.env.production` | new `.env.staging` / EAS `staging` profile |

---

## Phase 0 — One small code change (I do this)

**Why:** `cmd/api/main.go` only distinguishes `APP_ENV == "production"` from
everything else. On startup it **auto-runs migrations** unless `APP_ENV` is
`production`. If staging sets `APP_ENV=staging`, the API would auto-migrate on boot
— but we want migrations to run as a controlled CI pre-deploy step in *every*
deployed environment, exactly like prod. Leaving staging on auto-migrate would let
it drift from the prod migration path, which defeats the purpose of staging.

**Change:** treat "deployed" as the rule and "local dev" as the exception. Auto-migrate
and use pretty logs only when `APP_ENV` is empty or `development`; otherwise (staging,
production) skip startup migration and emit JSON logs.

```go
// deployed = staging or production; local dev leaves APP_ENV unset/development
isLocalDev := os.Getenv("APP_ENV") == "" || os.Getenv("APP_ENV") == "development"

// logging
if isLocalDev { /* tint pretty */ } else { /* slog JSON */ }

// migrations
if isLocalDev {
    runMigrations(os.Getenv("DATABASE_URL"))
}
```

This is behavior-preserving for both existing cases (local dev still auto-migrates
with pretty logs; prod still skips + JSON) and only adds correct handling for
`staging`. Small, self-contained, and I'll run `go build ./...` + `go vet ./...`
before committing.

---

## Phase 1 — Provision infrastructure (**⚑ YOU**, dashboard work)

None of this is code; it's account/dashboard provisioning I can't do without your
credentials. I've written it as a checklist you can work top-to-bottom.

### 1a. Clerk — staging instance **⚑ YOU**
- Decide: reuse the existing **Development** Clerk instance for staging, **or**
  create a dedicated staging instance. Recommendation: a **dedicated staging
  instance** so local dev and staging don't share a user pool (cleaner test data,
  and you can wipe staging users freely).
- From that instance, copy:
  - `CLERK_SECRET_KEY` (`sk_test_…`) → backend
  - `CLERK_PUBLISHABLE_KEY` (`pk_test_…`) → mobile
- Create the login test user in this instance (mirror the
  `claude_clerk_test@test.com` credentials from `CLAUDE.md` so I can drive staging).

### 1b. Cloudflare R2 — staging bucket **⚑ YOU**
- Create a new bucket, e.g. `reclaim-staging`.
- Create an API token scoped to that bucket; copy `R2_ACCESS_KEY_ID`,
  `R2_SECRET_ACCESS_KEY`. (`R2_ACCOUNT_ID` is the same account as prod.)

### 1c. Railway — staging environment + services **⚑ YOU**
1. In the `reclaim` Railway project → **Environments** → create a new environment
   named **`staging`** (fork from `prod` if Railway offers it — it copies service
   topology; you'll still re-point the variables below).
2. In `staging`, ensure three services exist:
   - **Postgres** (managed plugin) — Railway auto-injects `DATABASE_URL`; **do not
     set it manually**.
   - **API service** — deploy from this GitHub repo, Dockerfile path `Dockerfile`
     (repo root). **Name it `reclaim-staging`** (the deploy workflow targets this
     exact name).
   - **Gotenberg** — same image/config as the prod sidecar; note its internal URL
     for `GOTENBERG_URL`.
3. On the **API service** in `staging`, set Variables:

   | Variable | Value |
   |---|---|
   | `APP_ENV` | `staging` |
   | `CLERK_SECRET_KEY` | `sk_test_…` (from 1a) |
   | `CLERK_PUBLISHABLE_KEY` | `pk_test_…` (from 1a) |
   | `GOTENBERG_URL` | staging Gotenberg internal URL |
   | `R2_ACCOUNT_ID` | (same as prod) |
   | `R2_ACCESS_KEY_ID` | staging token (from 1b) |
   | `R2_SECRET_ACCESS_KEY` | staging token (from 1b) |
   | `R2_BUCKET_NAME` | `reclaim-staging` |

   `DATABASE_URL` is injected automatically — skip it.
4. **Railway deploy token for CI:** create a token that can deploy the `staging`
   environment (project/env-scoped token, or reuse the account `RAILWAY_TOKEN` if
   it already has staging access). Copy it for Phase 2.
5. **Domain (optional but recommended):** add a custom domain
   `staging.reclaim.construction` to the staging API service (or just use the
   Railway-generated `*.up.railway.app` URL). Whatever the final URL is, copy it —
   the mobile staging build points at it.

### 1d. Sentry (optional) **⚑ YOU**
- If/when Sentry is wired up, add a `staging` environment tag or a separate DSN so
  staging errors don't pollute prod. Not blocking.

---

## Phase 2 — GitHub environment + secrets (**⚑ YOU** for secret values)

1. In the repo → **Settings → Environments** → create environment **`staging`**
   (mirrors the existing `prod` environment).
2. Add these secrets to the `staging` environment **⚑ YOU** (only you can paste the
   values):
   - `STAGING_DATABASE_URL` — the staging Postgres connection string from Railway
     (Railway → Postgres service → Connect → external/public URL, with `sslmode`
     as required).
   - `RAILWAY_TOKEN` — the staging deploy token from step 1c.4 (scoped to this
     environment).

I'll reference these by name in the workflow; I never see the values.

---

## Phase 3 — CI/CD wiring (I do this)

### 3a. Staging deploy workflow
Add `.github/workflows/deploy-staging.yml`, structurally identical to `deploy.yml`
but:
- **Trigger:** `push` to the `staging` branch.
- **Environment:** `staging`.
- **Migrations:** run against `secrets.STAGING_DATABASE_URL`.
- **Deploy:** `railway up --service reclaim-staging` (Railway env selected via the
  scoped `RAILWAY_TOKEN`, or an explicit `--environment staging` flag).

This mirrors prod's "migrate → deploy" ordering, so staging exercises the exact
pre-deploy migration flow before prod ever does.

### 3b. Branch strategy (**decision needed — ⚑ YOU to confirm**)
I recommend a long-lived **`staging` branch**:
- Feature branch → PR → merge to `staging` → auto-deploys to staging → verify →
  PR/merge `staging` → `main` → prod.
- CI (`ci.yml`) already runs on all branches/PRs, so tests still gate everything.

Alternatives I can wire instead if you prefer: deploy staging on every `main`
merge and promote to prod manually, or a manual `workflow_dispatch` trigger. Tell
me which and I'll implement it — the workflow file is the only thing that changes.

---

## Phase 4 — Mobile staging target (I do this; **⚑ YOU** for the store/build account)

1. Add `mobile/.env.staging` (gitignored, so I'll add a
   `mobile/.env.staging.example` template and you fill the real one **⚑ YOU**):
   ```
   EXPO_PUBLIC_API_URL=https://staging.reclaim.construction   # or Railway URL
   EXPO_PUBLIC_CLERK_PUBLISHABLE_KEY=pk_test_…                 # staging Clerk
   ```
2. Add an EAS **`staging`** build profile (internal distribution) in a new
   `mobile/eas.json`, plus a `staging`/`localstaging` npm script mirroring the
   existing `localprod` pattern in `mobile/package.json`, so we can build/run the
   app against staging on a simulator or a TestFlight internal group.
3. **⚑ YOU** — any EAS/Apple credentials for an internal-distribution staging build
   (if you want it on a real device rather than just the simulator).

Note: the mobile app is a native client with no CORS dependency, so no backend
origin config is needed — only the two env vars above.

---

## Phase 5 — Verification

Once Phases 0–4 are live, I'll verify (and hand you the **⚑ YOU** steps that need
device/dashboard access):
- [ ] Push to `staging` branch → `deploy-staging.yml` runs green (migrate + deploy).
- [ ] `GET https://<staging-url>/health` returns OK.
- [ ] Staging API logs are JSON and show **no** startup auto-migration (confirms
      Phase 0 + `APP_ENV=staging`).
- [ ] Sign in on staging with the staging Clerk test user; create a job, add a
      room + line items (round-trips against staging Postgres).
- [ ] Generate a PDF → confirms Gotenberg + the `reclaim-staging` R2 bucket.
- [ ] Confirm staging data is fully isolated from prod (separate DB + bucket).

---

## Summary — what needs you (**⚑ YOU**), collected

1. **Clerk:** create/choose the staging instance; copy `sk_test_…` + `pk_test_…`;
   create the staging test user. *(Phase 1a)*
2. **R2:** create the `reclaim-staging` bucket + scoped token. *(Phase 1b)*
3. **Railway:** create the `staging` environment + Postgres + `reclaim-staging` API
   service + Gotenberg; set the API variables; create a deploy token; (optional)
   add the `staging.reclaim.construction` domain. *(Phase 1c)*
4. **GitHub:** create the `staging` environment and add `STAGING_DATABASE_URL` +
   `RAILWAY_TOKEN` secrets. *(Phase 2)*
5. **Confirm branch strategy** (long-lived `staging` branch recommended). *(Phase 3b)*
6. **Mobile:** fill `mobile/.env.staging`; provide EAS/Apple creds if you want a
   device build. *(Phase 4)*
7. **(Optional)** Sentry staging DSN/tag. *(Phase 1d)*

**What I'll do in the repo:** the Phase 0 `main.go` change, `deploy-staging.yml`,
`mobile/eas.json` + `.env.staging.example` + npm script, and this doc — each as
reviewable commits once you confirm the branch strategy in item 5.
