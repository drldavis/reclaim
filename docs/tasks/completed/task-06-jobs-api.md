# Plan: Task 6 — Jobs API

## Context
Tasks 3–5 have established the Go API scaffold, database schema, and sqlc store. The `jobs` table exists, and the store has typed methods for `InsertJob`, `GetJob`, and `ListJobsByTenant`. This task adds the update query for jobs, then wires up the full service and handler layers for the four job endpoints. The line items API (task 7) depends on these endpoints being in place.

---

## New sqlc Query — `db/queries/jobs.sql`

Add two queries to the file created in task 5. These cover the two `PATCH /jobs/:id` use cases: updating job metadata fields, and appending a room to the `rooms` JSONB array.

```sql
-- name: UpdateJobFields :one
UPDATE jobs
SET
  insured_name      = COALESCE($3, insured_name),
  insured_phone     = COALESCE($4, insured_phone),
  insured_email     = COALESCE($5, insured_email),
  property_address  = COALESCE($6, property_address),
  date_of_loss      = COALESCE($7, date_of_loss),
  date_started      = COALESCE($8, date_started),
  insurance_company = COALESCE($9, insurance_company),
  policy_number     = COALESCE($10, policy_number),
  claim_number      = COALESCE($11, claim_number),
  adjuster_name     = COALESCE($12, adjuster_name),
  adjuster_phone    = COALESCE($13, adjuster_phone),
  updated_at        = NOW()
WHERE id = $1
  AND tenant_id = $2
RETURNING *;

-- name: AppendRoom :one
UPDATE jobs
SET
  rooms      = rooms || $3::jsonb,
  updated_at = NOW()
WHERE id = $1
  AND tenant_id = $2
RETURNING *;
```

`UpdateJobFields` uses `COALESCE` so that `NULL` params leave existing values unchanged — the caller passes `NULL` for fields it does not want to modify. `AppendRoom` uses the JSONB `||` operator to append a new `{id, name}` object to the rooms array.

After adding these queries, re-run `sqlc generate` to regenerate `internal/store/jobs.sql.go`.

Add the uuid package as a Go module dependency:

```bash
go get github.com/google/uuid
```

---

## Service Layer — `internal/service/job.go`

**Package:** `package service`

```go
type JobService struct {
    q *store.Queries
}

func NewJobService(q *store.Queries) *JobService {
    return &JobService{q: q}
}
```

### `ListJobs(ctx, tenantID string, limit, offset int32) ([]store.Job, error)`
Call `q.ListJobsByTenant(ctx, store.ListJobsByTenantParams{TenantID: tenantID, Limit: limit, Offset: offset})` and return the result.

### `CreateJob(ctx, tenantID, userID string, p CreateJobParams) (store.Job, error)`
Call `q.InsertJob(ctx, store.InsertJobParams{TenantID: tenantID, CreatedBy: userID, ...p})` and return the result.

```go
type CreateJobParams struct {
    InsuredName      *string
    InsuredPhone     *string
    InsuredEmail     *string
    PropertyAddress  *string
    DateOfLoss       *time.Time
    DateStarted      *time.Time
    InsuranceCompany *string
    PolicyNumber     *string
    ClaimNumber      *string
    AdjusterName     *string
    AdjusterPhone    *string
}
```

All fields are pointers — the job can be created with partial data and filled in later.

### `GetJob(ctx, jobID, tenantID string) (store.Job, error)`
Call `q.GetJob(ctx, store.GetJobParams{ID: jobID, TenantID: tenantID})`. Return `ErrNotFound` if the row does not exist or belongs to a different tenant (pgx returns `pgx.ErrNoRows` — map this to `ErrNotFound`).

### `UpdateJob(ctx, jobID, tenantID string, p UpdateJobParams) (store.Job, error)`
Call `q.UpdateJobFields(ctx, store.UpdateJobFieldsParams{ID: jobID, TenantID: tenantID, ...p})`. Return `ErrNotFound` if the update matches zero rows.

```go
type UpdateJobParams = CreateJobParams  // same optional-field shape
```

### `AppendRoom(ctx, jobID, tenantID string, room AppendRoomParams) (store.Job, error)`
Construct a JSONB object `{"id": "<uuid>", "name": "<name>"}` and call `q.AppendRoom(ctx, store.AppendRoomParams{ID: jobID, TenantID: tenantID, Room: roomJSON})`. Return the updated job.

```go
type AppendRoomParams struct {
    ID   string
    Name string
}
```

Generate the room UUID in the service layer (`github.com/google/uuid` or `github.com/oklog/ulid` — prefer `uuid.New().String()` for consistency with the DB's `gen_random_uuid()`). The generated ID is included in the returned job's `rooms` array, which the client uses for subsequent line item writes.

**Sentinel errors** — define in `internal/service/errors.go` (create this file if task 7 hasn't yet):

```go
var (
    ErrNotFound   = errors.New("not found")
    ErrValidation = errors.New("validation error")
)
```

---

## Handler Layer — `internal/handler/job.go`

**Package:** `package handler`

```go
type JobHandler struct {
    svc *service.JobService
}

func NewJobHandler(svc *service.JobService) *JobHandler {
    return &JobHandler{svc: svc}
}
```

### Error mapping
| Service error | HTTP status |
|---|---|
| `ErrNotFound` | 404 |
| `ErrValidation` | 400 |
| any other error | 500 |

### `GET /jobs`
Query params: `limit` (default 20, max 100), `offset` (default 0).
- Extract `tenantID` from context via `middleware.TenantIDFromCtx`.
- Parse and clamp `limit`/`offset`.
- Call `svc.ListJobs`.
- Return `200` with a JSON array. Return `[]` (not null) when empty.

### `POST /jobs`
Request body:
```json
{
  "insured_name": "John Smith",
  "property_address": "123 Main St",
  "date_of_loss": "2024-01-15"
}
```
All fields optional. The job is created with whatever is provided.
- Decode body into `service.CreateJobParams`.
- Call `svc.CreateJob`.
- Return `201` with the created job.

### `GET /jobs/:id`
- Call `svc.GetJob`.
- On `ErrNotFound`, return `404`.
- Return `200` with the job.

### `PATCH /jobs/:id`
Handles two distinct operations based on request body shape:

**Update job fields:**
```json
{ "insured_name": "Jane Smith", "adjuster_phone": "555-1234" }
```

**Append a room:**
```json
{ "room": { "name": "Kitchen" } }
```

Detect which operation by checking whether the body contains a `"room"` key. If present, call `svc.AppendRoom` (the service generates the room UUID). If absent, call `svc.UpdateJob`. Return `200` with the updated job in both cases.

On `ErrNotFound`, return `404`.

---

## Route Registration

Add to the protected group in `cmd/api/main.go`:

```go
jobSvc := service.NewJobService(queries)
jobHandler := handler.NewJobHandler(jobSvc)

api.GET("/jobs", jobHandler.List)
api.POST("/jobs", jobHandler.Create)
api.GET("/jobs/:id", jobHandler.Get)
api.PATCH("/jobs/:id", jobHandler.Update)
```

---

## Verification
- [ ] `go build ./...` succeeds after adding the service and handler files
- [ ] `sqlc generate` produces updated `internal/store/jobs.sql.go` with `UpdateJobFields` and `AppendRoom` methods
- [ ] `GET /jobs` returns `[]` for a new tenant (not null)
- [ ] `POST /jobs` with an empty body returns 201 and a job with `null` fields
- [ ] `POST /jobs` with all fields populated returns 201 with those fields persisted
- [ ] `GET /jobs/:id` returns the job; requesting another tenant's job returns 404
- [ ] `PATCH /jobs/:id` with field updates merges correctly — only provided fields change
- [ ] `PATCH /jobs/:id` with `{ "room": { "name": "Kitchen" } }` appends a room to the `rooms` array; the returned job includes the new room with a generated UUID
- [ ] `PATCH /jobs/:id` for another tenant's job returns 404
- [ ] `GET /jobs` respects `limit` and `offset` query params
