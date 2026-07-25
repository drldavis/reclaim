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

### 1a. Clerk — reuse the dev instance **⚑ YOU**
- **Decided:** staging reuses the existing **Development** Clerk instance (no
  dedicated instance). Simpler and stays on the free tier; the only trade-off is a
  shared user/org pool between local dev and staging, which is fine at this stage.
- From the dev instance, copy:
  - `CLERK_SECRET_KEY` (`sk_test_…`) → backend
  - `CLERK_PUBLISHABLE_KEY` (`pk_test_…`) → mobile
- The `claude_clerk_test@test.com` test user already lives in this instance, so I
  can drive staging with the credentials in `CLAUDE.md` — no new user needed.
- Add the staging origins/redirect URLs to this instance's allowed list (the
  staging API domain + the mobile OAuth callback) so it serves both dev and staging.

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

### 3b. Branch strategy (**decided:** long-lived `staging` branch)
`deploy-staging.yml` triggers on push to a long-lived **`staging` branch**:
- Feature branch → PR → merge to `staging` → auto-deploys to staging → verify →
  PR/merge `staging` → `main` → prod.
- CI (`ci.yml`) already runs on all branches/PRs, so tests still gate everything.
- **⚑ YOU** (one-time): create the `staging` branch off `main` and push it so the
  workflow has something to fire on:
  `git checkout main && git pull && git checkout -b staging && git push -u origin staging`.

If you'd rather deploy staging on every `main` merge or via manual
`workflow_dispatch`, say so — the trigger block in `deploy-staging.yml` is the only
change.

---

## Phase 4 — Mobile staging target (DONE in repo; **⚑ YOU** to fill values)

The project doesn't use EAS Build — deployed backends are targeted via the
wrapper-script pattern (`with-prod-env.sh` + `localprod`), and release builds go
through the native `scripts/release-ios.sh`. So staging mirrors that exact pattern
rather than introducing EAS:

1. **`mobile/.env.staging`** — committed (public `EXPO_PUBLIC_` values, like
   `.env.production`), currently holding placeholders. **⚑ YOU:** replace the two
   values once staging is provisioned:
   ```
   EXPO_PUBLIC_API_URL=https://<staging-url>          # Railway URL or staging.reclaim.construction
   EXPO_PUBLIC_CLERK_PUBLISHABLE_KEY=pk_test_…         # the dev instance's publishable key
   ```
2. **`mobile/scripts/with-staging-env.sh`** — mirrors `with-prod-env.sh`, sourcing
   `.env.staging`.
3. **npm scripts** — `localstaging` (Metro) and `localstagingios` (simulator build)
   mirror `localprod` / `localprodios`.

Run the app against staging with `npm run localstaging` (or `localstagingios`).
The mobile app is a native client with no CORS dependency — only the two env vars
above matter. A TestFlight/device staging build can reuse `release-ios.sh` with the
staging env later if desired; not needed for simulator verification.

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
5. **Create the `staging` branch** off `main` and push it so `deploy-staging.yml`
   has a branch to fire on. *(Phase 3b)*
6. **Mobile:** fill the two real values in `mobile/.env.staging`. *(Phase 4)*
7. **(Optional)** Sentry staging DSN/tag. *(Phase 1d)*

**Done in the repo (this branch):**
- ✅ Phase 0 — `cmd/api/main.go`: deployed envs (staging/prod) skip startup
  auto-migration and use JSON logs; local dev unchanged. `go build`/`go vet` pass.
- ✅ Phase 3 — `.github/workflows/deploy-staging.yml` (push to `staging` →
  migrate `STAGING_DATABASE_URL` → `railway up --service reclaim-staging`).
- ✅ Phase 4 — `mobile/.env.staging` (placeholders), `scripts/with-staging-env.sh`,
  and `localstaging` / `localstagingios` npm scripts.
- ✅ This plan doc.

Everything in the **⚑ YOU** list above is what remains to make staging live.
