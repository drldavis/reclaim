# Reclaim — Technical Specification

> This is a living document. Items marked `[TBD]` should be resolved before implementation begins.

---

## 1. Architecture Overview

```
Mobile App (React Native/Expo)
    ↓ HTTPS/REST
Go REST API (Railway)
    ↓
PostgreSQL (Railway)
```

**Service responsibilities:**
- **Go API** — business logic, auth enforcement, data access
- **PostgreSQL** — source of truth for all structured data
- **Clerk** — identity, session management, org/tenant membership

---

## 2. Tech Stack

### Backend

| Concern | Decision | Notes |
|---|---|---|
| Language | Go | |
| API Style | REST | Better HTTP caching on mobile; simpler for MVP |
| Database | PostgreSQL (Railway managed) | |
| ORM/Query Builder | sqlc | Type-safe, compile-time SQL, zero deps |
| Migrations | golang-migrate | More widely used in Go ecosystem; good Railway compatibility |
| Auth | Clerk (`clerk-sdk-go`) | Multi-tenant org support; JWT validation server-side |
| File Storage | Cloudflare R2 | Zero egress fees; S3-compatible; presigned URLs |
| PDF Generation | Gotenberg (Railway sidecar) | HTML→PDF via headless Chrome; forms too complex for coordinate-based layout |
| Logging | `log/slog` (stdlib, Go 1.21+) | Structured JSON logs; Railway log viewer sufficient for MVP |
| Error Tracking | Sentry (`sentry-go`) | |
| Testing | testify + mockery | mockery auto-generates mocks from interfaces |

### Mobile (React Native / Expo)

| Concern | Decision | Notes |
|---|---|---|
| Navigation | Expo Router | File-based routing; native to Expo managed workflow |
| Server State | TanStack Query | Caching, background sync, optimistic updates |
| Client State | Zustand | UI state (modals, camera, form steps) |
| Forms | React Hook Form | Fewer re-renders than Formik; actively maintained |
| Camera | expo-camera | Stays in managed workflow; sufficient for basic photo capture |
| Push Notifications | Expo Push Notifications | Zero setup in managed workflow |
| Testing | Jest + React Native Testing Library | Unit/integration; Detox for critical E2E flows |

### CI/CD

| Concern | Decision | Notes |
|---|---|---|
| Pipeline | GitHub Actions | |
| Mobile Builds | EAS Build (`expo/expo-github-action@v8`) | Async builds; can take 10+ min |
| Backend Deploy | Railway CLI (`RAILWAY_TOKEN` secret) | |

### Technology-Level Deferrals

- **react-native-vision-camera** — requires ejecting from managed workflow; expo-camera is sufficient for MVP
- **Grafana Cloud / Datadog** — overkill until scale demands it; Railway log viewer + Sentry covers MVP
- **GraphQL** — revisit post-MVP if over/under-fetching becomes a problem

---

## 3. Database Schema

All tables include `created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`. UUIDs are used for all primary keys (`gen_random_uuid()`).

### tenants
```sql
CREATE TABLE tenants (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  clerk_org_id   TEXT NOT NULL UNIQUE,
  name           TEXT NOT NULL,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### users
```sql
CREATE TABLE users (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      UUID NOT NULL REFERENCES tenants(id),
  clerk_user_id  TEXT NOT NULL UNIQUE,
  email          TEXT NOT NULL,
  name           TEXT NOT NULL,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ON users(tenant_id);
```

### jobs
```sql
CREATE TABLE jobs (
  id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id          UUID NOT NULL REFERENCES tenants(id),
  created_by         UUID NOT NULL REFERENCES users(id),
  status             TEXT NOT NULL DEFAULT 'active'
                       CHECK (status IN ('active', 'completed', 'archived')),

  insured_name       TEXT,
  insured_phone      TEXT,
  insured_email      TEXT,
  property_address   TEXT,
  date_of_loss       DATE,
  date_started       DATE,
  insurance_company  TEXT,
  policy_number      TEXT,
  claim_number       TEXT,
  adjuster_name      TEXT,
  adjuster_phone     TEXT,

  -- most recently generated PDF submission packet (nullable until first generated)
  pdf_object_key     TEXT,
  pdf_generated_at   TIMESTAMPTZ,

  created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ON jobs(tenant_id);
CREATE INDEX ON jobs(status);
```

### rooms
```sql
CREATE TABLE rooms (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id     UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
  name       TEXT NOT NULL,
  sort_order INTEGER NOT NULL,
  UNIQUE (job_id, sort_order),
  UNIQUE (id, job_id)
);
```

The API still returns each job's ordered `rooms` array as `{id, name}` objects. Room IDs are stable UUIDs and are scoped through their owning job and tenant.

### line_items
```sql
CREATE TABLE line_items (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id      UUID NOT NULL REFERENCES jobs(id),
  item_name   TEXT NOT NULL,
  quantities  JSONB NOT NULL DEFAULT '{}',
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ON line_items(job_id);
CREATE UNIQUE INDEX ON line_items(job_id, item_name);
```

`quantities` is a JSONB map of `{room_id: quantity_string}` where room IDs reference relational `rooms` rows for the job. For job-level items (PPE, haul debris, etc.) that are not room-specific, the sentinel key `"job"` is used. Example: `{"room-uuid-1": "24 SF", "room-uuid-2": "12 LF"}`. Job-level example: `{"job": "3"}`.

---

## 4. API Endpoints

All endpoints require a valid Clerk JWT. The API extracts `org_id` from the JWT to scope all queries to the correct tenant. A user record is provisioned on first authenticated request if one does not exist (`upsert` on `clerk_user_id`).

List endpoints use offset-based pagination (`limit`, `offset` query params).

### Jobs
| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/jobs` | List jobs for the tenant. Offset-based pagination (`limit`, `offset` query params). |
| `POST` | `/jobs` | Create a new job. |
| `GET` | `/jobs/{id}` | Get job detail. |
| `PATCH` | `/jobs/{id}` | Update job fields. |

### Line Items
| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/jobs/{id}/line-items` | List all line items for a job |
| `POST` | `/jobs/{id}/line-items` | Create a line item with item_name and initial quantities |
| `PUT` | `/line-items/{id}/values/{roomId}` | Replace one room's complete line-item value |
| `DELETE` | `/line-items/{id}` | Delete a line item |

### PDF Generation

**Trigger — on-demand.** The field tech taps a "Generate PDF" / "Export" action on the job detail screen at any time (not tied to job status); the API renders on request.

**Delivery — stored in R2, link in-app.** The API renders via Gotenberg, uploads the result to R2, and records the object key + timestamp on the job (`pdf_object_key`, `pdf_generated_at` — see `jobs` schema above). Regenerating replaces the stored file/reference; there's no version history, just "most recent." The mobile app shows a "View/Share PDF" action that fetches a presigned URL (a temporary, auth-free download link) for the stored file.

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/jobs/{id}/pdf` | Render a submission packet PDF for the job via Gotenberg, upload to R2, and update `pdf_object_key`/`pdf_generated_at` |
| `GET` | `/jobs/{id}/pdf` | Return a presigned URL to the job's most recently generated PDF (404 if none generated yet) |

**Layout — new design, not a replica of the paper Demo Sheet.** The paper form was optimized for handwriting under time pressure (dense grid, abbreviations); none of those constraints apply to a generated document, and line items carry no pricing (`item_name` + quantities only), so this PDF is scope/quantity backup documentation, not a priced claim form — there's no regulatory or contractual format insurers require here. The primary user is the field tech/company, not the adjuster, so the layout optimizes for readability:

1. **Job header block** — insured name, property address, claim #, policy #, insurance company, adjuster name/phone, date of loss
2. **One section per room** — room name heading + a clean item/quantity table
3. **Job-Level section** — non-room items (PPE, haul debris, etc.) in their own table at the end

Organizing by room also mirrors how Xactimate/Symbility estimates are structured, which makes cross-referencing easier for the adjuster even though they're not the target user.

---

## 5. Key Flows

### 5a. Authentication & Tenant Resolution

Each company maps to a Clerk organization. Users are invited via Clerk's built-in invite flow. The backend validates the `org_id` claim from the Clerk JWT on every request.

```
Client                    API                      Clerk
  │                        │                          │
  │── Request + JWT ───────▶│                          │
  │                        │── Verify JWT ────────────▶│
  │                        │◀─ Claims (user_id, org_id)│
  │                        │                          │
  │                        │── Upsert user & tenant (if new)
  │                        │── Attach tenant_id to request context
  │                        │── Route handler runs with scoped context
```

Every handler receives a `RequestContext` that includes the resolved `tenantID` and `userID`. No handler performs its own auth check — this is enforced by middleware.

---

## 6. Line Item Schema

The `quantities` JSONB field stores a map of room ID to quantity string:

```json
{ "room-uuid-1": "24 SF", "room-uuid-2": "12 LF" }
```

Room IDs reference relational `rooms` rows on the job. Quantity strings are free-form text (e.g., "24 SF", "12 LF", "AH"). For job-level items not tied to a specific room, the sentinel key `"job"` is used: `{"job": "3"}`.

### Pre-defined Item List

The mobile app ships with the following hardcoded list of line items available for selection. `item_name` stores these strings exactly.

| # | Item Name |
|---|-----------|
| 1 | Contents Manipulation |
| 2 | Water Extraction |
| 3 | Plastic Protection/Cover Contents - SF |
| 4 | Containment Plastic - SF |
| 5 | Zippers |
| 6 | Detach Door |
| 7 | Floor Protection |
| 8 | Block Furniture |
| 9 | Temporary Decon Chamber # |
| 10 | Refrigerator |
| 11 | Washing Machine |
| 12 | Dryer |
| 13 | Dishwasher |
| 14 | Stove |
| 15 | Garbage Disposal |
| 16 | Detach Water Softener or RO |
| 17 | Lift Carpet for Drying - SF |
| 18 | Tear Out Carpet - SF |
| 19 | Tear Out Carpet Pad - SF |
| 20 | Tear Out Tack Strip - LF |
| 21 | Tear Out Laminate/Floating Floor - SF |
| 22 | Tear Out Wood Floor - SF |
| 23 | Tear Out Tile - SF |
| 24 | Tear Out Vinyl - SF |
| 25 | Tear Out Subfloor |
| 26 | Tear Out Drywall up to 2' High - LF |
| 27 | Tear Out Drywall up to 4' High - LF |
| 28 | Tear Out Drywall - SF |
| 29 | Tear Out Plaster - SF |
| 30 | Tear Out Paneling/Plywood - SF |
| 31 | Tear Out Insulation |
| 32 | Baseboard - LF |
| 33 | Tear Out Trim / Door Casing - LF |
| 34 | Detach Upper Cabinets - LF |
| 35 | Detach Lower Cabinets - LF |
| 36 | Detach Full Height Cabinets - LF |
| 37 | Detach Lowers & Prop Countertops - LF |
| 38 | Detach Countertop - Granite/Solid Surface - SF |
| 39 | Detach Countertop - Tile - SF |
| 40 | Detach Countertop Laminate - LF |
| 41 | Detach Backsplash - LF |
| 42 | Tear Out Toe Kick - LF |
| 43 | Detach Vanity Lower Cab/Single Unit - LF |
| 44 | Detach Vanity Counter Top |
| 45 | Detach Sink - Single (remove from counter) |
| 46 | Detach Sink - Double (remove from counter) |
| 47 | Detach Sink - Pedestal |
| 48 | Tear Out Surround |
| 49 | Tear Out Surround - Fiberglass (1 Piece) |
| 50 | Tear Out Tile Shower (walls + floor) - SF |
| 51 | Tear Out Shower Pan - Fiberglass |
| 52 | Tear Out Shower Pan - Concrete - SF |
| 53 | Tear Out Tub |
| 54 | Shower Door(s) |
| 55 | Shower Enclosure (ex. Glass wall/half wall) - SF |
| 56 | Shower/Tub - Spout/Head/Handle |
| 57 | Detach Mirror - SF |
| 58 | Detach Supply Line |
| 59 | Detach P-Trap |
| 60 | Angle Stop - Cap/Replace |
| 61 | Cap Plumbing Line # |
| 62 | Toilet |
| 63 | Water Heater |
| 64 | Install Temp Sink |
| 65 | Temp Sink - Detach/Reset |
| 66 | HVAC |
| 67 | Mask Vents |
| 68 | Cat 1/2 Cleaning |
| 69 | HEPA Vacuuming - HR |
| 70 | Apply Antimicrobial - SF |
| 71 | Cat 3 Cleaning |
| 72 | HEPA Vacuuming - SF |
| 73 | Apply Antimicrobial - SF (Cat 3) |
| 74 | Clean/Sanitize Surface/Pre - SF |
| 75 | Clean/Sanitize Surface/Post - SF |
| 76 | Clean Studs Heavy - SF |
| 77 | Sealing/Encapsulation/Wire Brush |
| 78 | PPE - Suit Per Job # |
| 79 | PPE - Respirator Per Job # |
| 80 | PPE - 2 Pack Cartridge # |
| 81 | Haul Debris - # Truck Loads |
| 82 | HEPA Vac Filter |
| 83 | Air Scrubber HEPA Filter |

Items 78–83 are job-level (not room-specific). The app uses the `"job"` sentinel key for these in the `quantities` map.

---

## 7. Mobile App Structure

Using Expo Router's file-based routing. Auth is enforced via a layout guard — unauthenticated users are redirected to `/(auth)/sign-in`.

```
app/
├── (auth)/
│   └── sign-in.tsx               # Clerk sign-in screen
└── (app)/
    ├── _layout.tsx               # Auth guard + Clerk session provider
    ├── index.tsx                 # Jobs list (home)
    └── jobs/
        ├── new.tsx               # Create job form (job details only — step 1)
        └── [id]/
            ├── index.tsx         # Job detail (rooms list + job header) — also the post-creation hub
            ├── edit.tsx          # Edit job fields
            └── rooms/
                ├── new.tsx       # Add room + pick items (bottom sheet item picker)
                └── [roomId].tsx  # Room view (items + inline quantity editing)
```

**Creation flow:** `new.tsx` → `POST /jobs` → redirect to `[id]/index.tsx`. Rooms are added from the job detail screen at any time — during initial setup or on return visits.

**State management boundaries:**
- **TanStack Query** — all server state: job lists, job detail, line items
- **Zustand** — ephemeral UI state: modal/sheet visibility
- **React Hook Form** — all form state (job creation, job editing, room creation)

For detailed screen interfaces and component contracts, see `mobile-interface-design.md`.

---

## 8. Infrastructure & Environments

### Environments

Single deployed environment: **prod** (Railway). No dev environment — overhead isn't justified for a solo project at MVP stage. Add a dev environment if/when the team grows and shared deployed state becomes necessary.

Local development uses Docker Compose for Postgres. A `.env.local` file points the local API at the dev Clerk instance.

### Services (Railway — prod only)

| Service | Type |
|---------|------|
| Go API | Railway service (Docker) |
| PostgreSQL | Railway managed plugin |

### Migrations

golang-migrate. Migrations live in `db/migrations/` as numbered SQL files (`000001_init.up.sql` / `000001_init.down.sql`). Migrations run at API startup locally; in prod they run as a pre-deploy step in CI.

### CI/CD (GitHub Actions)

| Trigger | Jobs |
|---------|------|
| PR open/push | Go tests, go vet, golangci-lint, mobile lint + unit tests |
| Merge to `main` | Run migrations → deploy API to prod (Railway CLI) |

---

## 9. Deferred / Out of Scope

These are intentionally excluded from this spec and should not influence MVP implementation decisions:

- Photo capture
- Task sign-off
- Role-based access control
- Web app
- Offline mode (would require SQLite + sync queue + Expo TaskManager)
- Custom line item configuration
- Push notifications (infrastructure is in place via Expo, but no use case in MVP)
