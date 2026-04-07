# Plan: Task 7 — Document Type Definitions

## Context
Tasks 1–6 established the full infrastructure: local dev, Railway, API scaffolding, migrations, sqlc-generated store, and R2 photo flow. The `documents` table exists in Postgres with a `doc_type TEXT` column and a `data JSONB` column. The sqlc query layer (from task 5) already includes `InsertDocument`, `GetDocumentByID`, `ListDocumentsByJobID`, and `UpdateDocumentData` (via `data = data || $new_data::jsonb` merge). This task defines the Go structs that map to each document type's JSONB shape and implements the four document endpoints.

---

## Step 1 — Document Data Types (`internal/document/types.go`)

**Package:** `package document`

All fields use `omitempty` so partial payloads marshal cleanly. All fields are pointers or slices (never value types) so that a field's absence is distinguishable from a zero value during JSON unmarshaling — consistent with the spec's rule that all fields are optional at save time.

```go
package document

// DocType is the enumeration of valid document types.
type DocType string

const (
    DocTypeDailyLog      DocType = "daily_log"
    DocTypeDemoSheet     DocType = "demo_sheet"
    DocTypeMoisturePoint DocType = "moisture_point"
    DocTypeEquipmentLog  DocType = "equipment_log"
)

// ValidDocTypes is the set of accepted doc_type values.
var ValidDocTypes = map[DocType]struct{}{
    DocTypeDailyLog:      {},
    DocTypeDemoSheet:     {},
    DocTypeMoisturePoint: {},
    DocTypeEquipmentLog:  {},
}

// IsValid reports whether dt is one of the four known doc types.
func (dt DocType) IsValid() bool {
    _, ok := ValidDocTypes[dt]
    return ok
}

// --- Daily Log ---

type DailyLogData struct {
    WhatHappened     *string            `json:"what_happened,omitempty"`
    HumidityReadings []HumidityReading  `json:"humidity_readings,omitempty"`
    DailyNotes       []DailyNote        `json:"daily_notes,omitempty"`
}

type HumidityReading struct {
    Date     string  `json:"date,omitempty"`
    Location string  `json:"location,omitempty"`
    RH       float64 `json:"rh,omitempty"`
    Temp     float64 `json:"temp,omitempty"`
    GPP      float64 `json:"gpp,omitempty"`
}

type DailyNote struct {
    Date              string  `json:"date,omitempty"`
    TechCount         int     `json:"tech_count,omitempty"`
    AfterHours        bool    `json:"after_hours,omitempty"`
    Activity          string  `json:"activity,omitempty"`
    StartTime         string  `json:"start_time,omitempty"`
    EndTime           string  `json:"end_time,omitempty"`
    CustomerInitials  string  `json:"customer_initials,omitempty"`
}

// --- Demo Sheet ---

type DemoSheetData struct {
    LineItems []DemoLineItem `json:"line_items,omitempty"`
}

type DemoLineItem struct {
    ItemName string         `json:"item_name,omitempty"`
    Rooms    []DemoRoomQty  `json:"rooms,omitempty"`
}

type DemoRoomQty struct {
    RoomID   string `json:"room_id,omitempty"`
    Quantity string `json:"quantity,omitempty"`
}

// --- Moisture Point ---

type MoisturePointData struct {
    Points []MoisturePoint `json:"points,omitempty"`
}

type MoisturePoint struct {
    Label    string             `json:"label,omitempty"`
    Readings []MoistureReading  `json:"readings,omitempty"`
}

type MoistureReading struct {
    Date        string  `json:"date,omitempty"`
    Material    string  `json:"material,omitempty"`
    MoisturePct float64 `json:"moisture_pct,omitempty"`
}

// --- Equipment Log ---

type EquipmentLogData struct {
    Equipment []EquipmentEntry `json:"equipment,omitempty"`
}

type EquipmentEntry struct {
    Type        string        `json:"type,omitempty"`
    Room        string        `json:"room,omitempty"`
    DateSet     string        `json:"date_set,omitempty"`
    DatePickedUp string       `json:"date_picked_up,omitempty"`
    DailyChecks []DailyCheck  `json:"daily_checks,omitempty"`
}

type DailyCheck struct {
    Date    string `json:"date,omitempty"`
    Checked bool   `json:"checked,omitempty"`
}
```

These types are used in the handler layer for deserialization/serialization on read. On write, the raw JSON payload is passed through to the store without re-encoding through a typed struct (see PATCH note in Step 3).

---

## Step 2 — Service Layer (`internal/service/document.go`)

**Package:** `package service`

The service layer owns tenant-scoping checks and coordinates between the store and any business logic. All methods receive `ctx context.Context` (which carries `tenantID` and `userID` via the auth middleware).

```go
package service

import (
    "context"
    "encoding/json"

    "github.com/drldavis/reclaim/internal/document"
    "github.com/drldavis/reclaim/internal/store"
)

type DocumentService struct {
    q *store.Queries
}

func NewDocumentService(q *store.Queries) *DocumentService {
    return &DocumentService{q: q}
}

// CreateDocument inserts a new document row after validating doc_type.
// Returns the created document. Returns ErrInvalidDocType if doc_type is unknown.
func (s *DocumentService) CreateDocument(ctx context.Context, jobID, createdBy string, docType document.DocType, data json.RawMessage) (store.Document, error)

// ListDocuments returns all documents for a job, scoped to the tenant.
// Returns ErrNotFound if the job doesn't belong to the tenant.
func (s *DocumentService) ListDocuments(ctx context.Context, jobID, tenantID string) ([]store.Document, error)

// GetDocument returns a single document by ID, scoped to the tenant via the parent job.
// Returns ErrNotFound if no matching document exists for this tenant.
func (s *DocumentService) GetDocument(ctx context.Context, documentID, tenantID string) (store.Document, error)

// PatchDocument merges the provided JSON payload into the existing data field.
// Scopes to tenant. Returns ErrNotFound if the document doesn't belong to this tenant.
func (s *DocumentService) PatchDocument(ctx context.Context, documentID, tenantID string, patch json.RawMessage) (store.Document, error)
```

**Tenant scoping strategy:** For `ListDocuments`, the store uses `store.ListDocumentsByJob` — the query joins `documents` with `jobs` on `job_id` and filters by `jobs.tenant_id`. For `GetDocument` and `PatchDocument`, the store uses `store.GetDocument` — the query fetches the document by ID, then verifies `jobs.tenant_id = $tenantID` via a join. This is a single SQL query, not two round-trips.

**Sentinel errors** (defined in `internal/service/errors.go`):

```go
var (
    ErrNotFound       = errors.New("not found")
    ErrInvalidDocType = errors.New("invalid doc_type")
)
```

---

## Step 3 — Handler Layer (`internal/handler/document.go`)

**Package:** `package handler`

One handler file for all document endpoints. The handler struct holds a `*service.DocumentService`.

```go
package handler

import (
    "encoding/json"
    "net/http"

    "github.com/go-chi/chi/v5"
    "github.com/drldavis/reclaim/internal/auth"
    "github.com/drldavis/reclaim/internal/document"
    "github.com/drldavis/reclaim/internal/service"
)

type DocumentHandler struct {
    svc *service.DocumentService
}

func NewDocumentHandler(svc *service.DocumentService) *DocumentHandler {
    return &DocumentHandler{svc: svc}
}

// DocumentRouter returns a chi router with all document routes mounted.
// Caller mounts this under the protected group in main.go.
func DocumentRouter(h *DocumentHandler) chi.Router {
    r := chi.NewRouter()

    // Job-scoped
    r.Post("/jobs/{jobID}/documents", h.CreateDocument)
    r.Get("/jobs/{jobID}/documents", h.ListDocuments)

    // Document-scoped
    r.Get("/documents/{id}", h.GetDocument)
    r.Patch("/documents/{id}", h.PatchDocument)

    return r
}
```

### `POST /jobs/{jobID}/documents`

Request body:

```json
{ "doc_type": "daily_log", "data": { ... } }
```

Handler outline:

1. Decode request body into `struct { DocType document.DocType; Data json.RawMessage }`.
2. Call `docType.IsValid()` — if false, write `400` with `{"error": "invalid doc_type"}`.
3. Extract `tenantID` and `userID` from context via `auth.TenantIDFromCtx` / `auth.UserIDFromCtx`.
4. Call `svc.CreateDocument(ctx, jobID, userID, docType, data)`.
5. On `service.ErrNotFound` (job doesn't belong to tenant), write `404`.
6. On success, write `201` with the created document serialized as JSON.

Response shape:

```json
{
  "id": "uuid",
  "job_id": "uuid",
  "doc_type": "daily_log",
  "data": { ... },
  "created_at": "RFC3339",
  "updated_at": "RFC3339"
}
```

### `GET /jobs/{jobID}/documents`

Handler outline:

1. Extract `tenantID` from context.
2. Call `svc.ListDocuments(ctx, jobID, tenantID)`.
3. On `service.ErrNotFound`, write `404`.
4. Write `200` with a JSON array of documents (same shape as above).

The `data` field is returned as raw JSON (already stored as `json.RawMessage` from the store); no struct deserialization needed for list responses.

### `GET /documents/{id}`

Handler outline:

1. Extract `tenantID` from context.
2. Call `svc.GetDocument(ctx, chi.URLParam(r, "id"), tenantID)`.
3. On `service.ErrNotFound`, write `404`.
4. Write `200` with the document.

The response includes a typed `data` field. The handler unmarshals `data` into the appropriate typed struct based on `doc_type`, then re-serializes the whole response so the client gets a consistent shape:

```go
func marshalDocumentResponse(doc store.Document) ([]byte, error) {
    // Unmarshal data into the correct typed struct based on doc.DocType,
    // then marshal the envelope. This validates the stored JSON is well-formed
    // and produces a consistently typed response.
    switch document.DocType(doc.DocType) {
    case document.DocTypeDailyLog:
        var data document.DailyLogData
        // ...
    case document.DocTypeDemoSheet:
        var data document.DemoSheetData
        // ...
    case document.DocTypeMoisturePoint:
        var data document.MoisturePointData
        // ...
    case document.DocTypeEquipmentLog:
        var data document.EquipmentLogData
        // ...
    }
    // ...
}
```

For `ListDocuments`, skip this deserialization step — return `data` as raw JSON to avoid the per-row overhead on a list endpoint.

### `PATCH /documents/{id}`

Request body: a partial JSON object matching the document type's schema. No wrapper — the body _is_ the data patch.

Handler outline:

1. Read the raw request body as `json.RawMessage`.
2. Validate it's valid JSON (unmarshal into `json.RawMessage` — decoder returns an error if malformed).
3. Extract `tenantID` from context.
4. Call `svc.PatchDocument(ctx, chi.URLParam(r, "id"), tenantID, patch)`.
5. On `service.ErrNotFound`, write `404`.
6. Write `200` with the updated document.

The merge itself happens in the store via `data = data || $patch::jsonb`. The handler does not need to read-modify-write; it just passes the patch payload through.

---

## Step 4 — Route Registration (`cmd/api/main.go`)

Mount the document routes on the protected router group:

```go
r.Group(func(r chi.Router) {
    r.Use(auth.Middleware)

    docHandler := handler.NewDocumentHandler(
        service.NewDocumentService(queries),
    )
    r.Mount("/", handler.DocumentRouter(docHandler))

    // ... other resource routers
})
```

---

## Verification

- [ ] `go build ./...` succeeds after adding `internal/document/types.go`, `internal/service/document.go`, and `internal/handler/document.go`
- [ ] `POST /jobs/{id}/documents` with a valid `doc_type` and `data` returns `201` and a persisted document row
- [ ] `POST /jobs/{id}/documents` with an unknown `doc_type` (e.g., `"invoice"`) returns `400` with `{"error": "invalid doc_type"}`
- [ ] `POST /jobs/{id}/documents` for a job belonging to a different tenant returns `404`
- [ ] `GET /jobs/{id}/documents` returns an array of documents; returns `[]` (not null) when no documents exist
- [ ] `GET /documents/{id}` returns the full document with typed `data`; returns `404` for a document owned by another tenant
- [ ] `PATCH /documents/{id}` with a partial payload preserves fields not present in the patch (verify in DB: `SELECT data FROM documents WHERE id = $id`)
- [ ] `PATCH /documents/{id}` with malformed JSON returns `400`
- [ ] `PATCH /documents/{id}` for another tenant's document returns `404`
- [ ] All four doc types (`daily_log`, `demo_sheet`, `moisture_point`, `equipment_log`) round-trip correctly through create → get → patch → get
