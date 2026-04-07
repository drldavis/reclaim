# Reclaim — Technical Specification

> This is a living document. Sections marked `[TBD]` correspond to open questions in `open_questions.md`. Work can proceed on all other sections.

---

## 1. Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                        Mobile App                           │
│               React Native (Expo Managed)                   │
│         Expo Router · TanStack Query · Zustand              │
└────────────────────────┬────────────────────────────────────┘
                         │ HTTPS / REST
                         ▼
┌─────────────────────────────────────────────────────────────┐
│                      Go REST API                            │
│                   Railway (prod/dev)                        │
│          Clerk JWT validation on every request              │
└────┬────────────────┬──────────────────┬────────────────────┘
     │                │                  │
     ▼                ▼                  ▼
┌─────────┐   ┌──────────────┐   ┌─────────────────┐
│Postgres │   │Cloudflare R2 │   │   Gotenberg     │
│(Railway)│   │(photos, PDFs)│   │(Railway sidecar)│
└─────────┘   └──────────────┘   └─────────────────┘
                         ▲
                         │ presigned PUT (direct upload)
                    Mobile App
```

**Service responsibilities:**
- **Go API** — business logic, auth enforcement, data access, PDF orchestration
- **PostgreSQL** — source of truth for all structured data
- **Cloudflare R2** — binary storage (photos, generated PDFs); client uploads photos directly via presigned URLs
- **Gotenberg** — stateless HTML→PDF conversion; called only by the API, never by the client
- **Clerk** — identity, session management, org/tenant membership

---

## 2. Database Schema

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

  -- [TBD Q1: confirm these fields and add any missing ones]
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

  -- [TBD Q6: rooms stored as a jsonb array of {id, name} objects]
  rooms              JSONB NOT NULL DEFAULT '[]',

  -- [TBD Q5: work authorization checkboxes]
  work_auth_signed        BOOLEAN NOT NULL DEFAULT FALSE,
  health_disclosure_signed BOOLEAN NOT NULL DEFAULT FALSE,
  early_equip_removal     BOOLEAN NOT NULL DEFAULT FALSE,

  created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ON jobs(tenant_id);
CREATE INDEX ON jobs(status);
```

### tasks
```sql
CREATE TABLE tasks (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id         UUID NOT NULL REFERENCES jobs(id),
  created_by     UUID NOT NULL REFERENCES users(id),

  -- [TBD Q2/Q3: task type enum to be finalized]
  task_type      TEXT NOT NULL,
  description    TEXT,
  location       TEXT,

  signed_off_by  UUID REFERENCES users(id),
  signed_off_at  TIMESTAMPTZ,

  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ON tasks(job_id);
```

### photos
```sql
CREATE TABLE photos (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  task_id        UUID NOT NULL REFERENCES tasks(id),
  uploaded_by    UUID NOT NULL REFERENCES users(id),
  r2_object_key  TEXT NOT NULL,
  confirmed      BOOLEAN NOT NULL DEFAULT FALSE,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ON photos(task_id);
```

### documents
Document form data is stored as JSONB. Each document type has a known schema (see Section 6). This avoids a separate table per document type while keeping queries simple for MVP.

```sql
CREATE TABLE documents (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id         UUID NOT NULL REFERENCES jobs(id),
  created_by     UUID NOT NULL REFERENCES users(id),
  doc_type       TEXT NOT NULL
                   CHECK (doc_type IN ('daily_log', 'demo_sheet', 'moisture_point', 'equipment_log')),
  data           JSONB NOT NULL DEFAULT '{}',
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ON documents(job_id);
CREATE INDEX ON documents(doc_type);
```

### submission_packets
```sql
CREATE TABLE submission_packets (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id         UUID NOT NULL REFERENCES jobs(id),
  generated_by   UUID NOT NULL REFERENCES users(id),
  r2_object_key  TEXT NOT NULL,
  generated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ON submission_packets(job_id);
```

---

## 3. API Endpoints

All endpoints require a valid Clerk JWT. The API extracts `org_id` from the JWT to scope all queries to the correct tenant. A user record is provisioned on first authenticated request if one does not exist (`upsert` on `clerk_user_id`).

### Jobs
| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/jobs` | List jobs for the tenant. Offset-based pagination (`limit`, `offset` query params). |
| `POST` | `/jobs` | Create a new job. |
| `GET` | `/jobs/{id}` | Get job detail (includes tasks, documents, packets). |
| `PATCH` | `/jobs/{id}` | Update job fields. |

### Tasks
| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/jobs/{id}/tasks` | Add a task to a job. |
| `GET` | `/jobs/{id}/tasks` | List tasks for a job. |
| `GET` | `/tasks/{id}` | Get task detail (includes photos). |
| `PATCH` | `/tasks/{id}` | Update task fields. Blocked if signed off. |
| `POST` | `/tasks/{id}/sign-off` | Sign off on a task. Records user + timestamp. |
| `DELETE` | `/tasks/{id}/sign-off` | Revoke sign-off. [TBD Q9: confirm this is allowed] |

### Photos
| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/tasks/{id}/photos` | Request a presigned upload URL. Returns `{photo_id, upload_url}`. |
| `POST` | `/photos/{id}/confirm` | Mark photo upload as complete after client finishes PUT to R2. |
| `DELETE` | `/photos/{id}` | Delete a photo. Blocked if parent task is signed off. |

### Documents
| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/jobs/{id}/documents` | Create a document of a given type. |
| `GET` | `/jobs/{id}/documents` | List documents for a job. |
| `GET` | `/documents/{id}` | Get document detail. |
| `PATCH` | `/documents/{id}` | Update document data. |

### Submission Packets
| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/jobs/{id}/generate-packet` | Trigger PDF generation. Async — returns `202 Accepted` with a packet ID. [TBD Q8: warn vs block on unsigned tasks] |
| `GET` | `/packets/{id}` | Get packet status and presigned download URL once ready. |

---

## 4. Key Flows

### 4a. Authentication & Tenant Resolution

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

### 4b. Photo Upload

```
Client                         API                    R2
  │                             │                      │
  │── POST /tasks/{id}/photos ──▶│                      │
  │                             │── INSERT photo row   │
  │                             │   (confirmed=false)  │
  │◀── { photo_id, upload_url } │                      │
  │                             │                      │
  │── PUT upload_url (binary) ───────────────────────▶│
  │◀── 200 OK ─────────────────────────────────────── │
  │                             │                      │
  │── POST /photos/{id}/confirm ▶│                      │
  │                             │── UPDATE confirmed=true
  │◀── 200 OK ──────────────────│                      │
```

Photos with `confirmed=false` older than 24 hours can be cleaned up in a background job (post-MVP). For MVP, only confirmed photos are included in packet generation and task detail responses.

### 4c. Packet Generation

```
Client              API                  Postgres    Gotenberg      R2
  │                  │                      │            │           │
  │── POST /jobs/{id}/generate-packet ──────│            │           │
  │                  │── Query full job ───▶│            │           │
  │                  │◀─ job + tasks +      │            │           │
  │                  │   photos + docs      │            │           │
  │◀── 202 { id } ──│                      │            │           │
  │                  │── Render HTML templates           │           │
  │                  │── POST HTML ──────────────────▶  │           │
  │                  │◀─ PDF bytes ──────────────────── │           │
  │                  │── PUT PDF ──────────────────────────────────▶│
  │                  │── INSERT submission_packet        │           │
  │                  │                      │            │           │
  │── GET /packets/{id} ────────────────────│            │           │
  │◀── { status, download_url } ───────────│            │           │
```

Packet generation is synchronous for MVP (the `202` is aspirational scaffolding — the endpoint can block and return the packet ID on completion until job sizes warrant async). Gotenberg runs as a sidecar on Railway, not exposed externally.

---

## 5. Document Data Schemas (JSONB)

These are the expected shapes stored in `documents.data`. All fields are optional at save time — documents can be partially filled.

### Daily Log
```json
{
  "what_happened": "string",
  "humidity_readings": [
    {
      "date": "YYYY-MM-DD",
      "location": "affected_area | unaffected_area | outdoors | dehu_one | dehu_two | ac_unit",
      "rh": "number",
      "temp": "number",
      "gpp": "number"
    }
  ],
  "daily_notes": [
    {
      "date": "YYYY-MM-DD",
      "tech_count": "number",
      "after_hours": "boolean",
      "activity": "string",
      "start_time": "string",
      "end_time": "string",
      "customer_initials": "string"
    }
  ]
}
```

### Demo Sheet
```json
{
  "line_items": [
    {
      "item_name": "string",
      "rooms": [
        { "room_id": "uuid", "quantity": "string" }
      ]
    }
  ]
}
```
`room_id` references the job's `rooms` JSONB array.

### Moisture Point
```json
{
  "points": [
    {
      "label": "string",
      "readings": [
        {
          "date": "YYYY-MM-DD",
          "material": "DW | C | PI | PN | PB | SPW | PW | CO | B",
          "moisture_pct": "number"
        }
      ]
    }
  ]
}
```

### Equipment Log
```json
{
  "equipment": [
    {
      "type": "AM | Dehu | H | Duct | AX",
      "room": "string",
      "date_set": "YYYY-MM-DD",
      "date_picked_up": "YYYY-MM-DD",
      "daily_checks": [
        { "date": "YYYY-MM-DD", "checked": "boolean" }
      ]
    }
  ]
}
```

---

## 6. Mobile App Structure

Using Expo Router's file-based routing. Auth is enforced via a layout guard — unauthenticated users are redirected to `/(auth)/sign-in`.

```
app/
├── (auth)/
│   └── sign-in.tsx               # Clerk sign-in screen
└── (app)/
    ├── _layout.tsx               # Auth guard + Clerk session provider
    ├── index.tsx                 # Jobs list (home)
    ├── jobs/
    │   ├── new.tsx               # Create job form
    │   └── [id]/
    │       ├── index.tsx         # Job detail (tasks + documents + generate packet)
    │       ├── edit.tsx          # Edit job fields
    │       ├── tasks/
    │       │   ├── new.tsx       # Add task form + camera
    │       │   └── [taskId].tsx  # Task detail (photos + sign-off)
    │       └── documents/
    │           ├── new.tsx       # Document type picker
    │           └── [docId].tsx   # Document form (type-specific)
    └── packets/
        └── [id].tsx              # Packet status + view/share
```

**State management boundaries:**
- **TanStack Query** — all server state: job lists, job detail, tasks, documents, packet status
- **Zustand** — ephemeral UI state: camera flow, multi-step form progress, modal visibility
- **React Hook Form** — all form state (job creation, task creation, document forms)

---

## 7. Infrastructure & Environments

### Railway Environments

| Environment | Purpose | Notes |
|-------------|---------|-------|
| `dev` | Developer integration | Shared dev DB; developers run API locally against this DB |
| `prod` | Production | Isolated; no developer access to data |

Local development uses Docker Compose for Postgres and Gotenberg. A `.env.local` file points the local API at the dev R2 bucket and dev Clerk instance.

### Services per Environment (Railway)

| Service | Type |
|---------|------|
| Go API | Railway service (Docker) |
| Gotenberg | Railway service (Docker, internal only) |
| PostgreSQL | Railway managed plugin |

Gotenberg is not exposed via a public port. The API communicates with it over Railway's internal network using the service's private hostname.

### Migrations

golang-migrate. Migrations live in `db/migrations/` as numbered SQL files (`000001_init.up.sql` / `000001_init.down.sql`). Migrations run at API startup in dev; in prod they run as a pre-deploy step in CI.

### CI/CD (GitHub Actions)

| Trigger | Jobs |
|---------|------|
| PR open/push | Go tests, go vet, golangci-lint, mobile lint + unit tests |
| Merge to `main` | Run migrations → deploy API to prod (Railway CLI) |

---

## 8. PDF Template Strategy

HTML templates live in `internal/templates/` and are embedded into the Go binary via `//go:embed`. The API renders them with Go's `html/template` package before POSTing the rendered HTML to Gotenberg.

One template per document type, plus a cover page template and a task-photos template:

```
internal/templates/
├── cover_page.html
├── daily_log.html
├── demo_sheet.html
├── moisture_point.html
├── equipment_log.html
└── task_photos.html
```

Gotenberg receives a single HTML payload (all sections concatenated with page-break CSS) and returns one PDF.

---

## 9. Deferred / Out of Scope

These are intentionally excluded from this spec and should not influence MVP implementation decisions:

- Offline mode
- Role-based access control
- Web app
- Email / portal delivery of packets
- Custom form builder
- Signature pad (using text-based approval for MVP — see Q11)
- Push notifications (infrastructure is in place via Expo, but no use case in MVP)
- Background job queue (packet generation is synchronous for MVP)
