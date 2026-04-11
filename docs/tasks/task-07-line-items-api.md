# Plan: Task 7 — Line Items API

## Context
By the time this task runs, the Go API scaffold (task 3), database migrations (task 4), sqlc store (task 5), and the Jobs API (task 6) are all in place. The `line_items` table exists, and the store layer has typed methods for inserting, fetching, listing, updating, and deleting line items. This task wires up the service and handler layers and registers the four line item endpoints.

Line items represent rows in the Demo Sheet grid — each row is a demolition item name paired with a JSONB map of room IDs to quantity strings. The `quantities` field is updated via a shallow JSONB merge so that updating one room's quantity does not erase other rooms.

---

## Service Layer — `internal/service/line_item.go`

**Package:** `package service`

Owns all business logic for the line item endpoints. Receives `*store.Queries` as a constructor dependency.

```go
type LineItemService struct {
    q *store.Queries
}

func NewLineItemService(q *store.Queries) *LineItemService {
    return &LineItemService{q: q}
}
```

### `ListLineItems(ctx, jobID, tenantID string) ([]store.LineItem, error)`
1. Call `store.ListLineItemsByJob(ctx, store.ListLineItemsByJobParams{JobID: jobID, TenantID: tenantID})`.
2. Return the results. If the job belongs to a different tenant, the query returns an empty slice (not an error) — the service returns `[]` consistently.

### `CreateLineItem(ctx, jobID, tenantID, itemName string, initialQuantities json.RawMessage) (store.LineItem, error)`
1. Validate `itemName` is non-empty — return a validation error if not.
2. Verify the job belongs to the tenant by attempting to fetch it: `store.GetJob(ctx, store.GetJobParams{ID: jobID, TenantID: tenantID})`. Return `ErrNotFound` if not found.
3. Call `store.InsertLineItem(ctx, store.InsertLineItemParams{JobID: jobID, ItemName: itemName, RoomQuantities: initialQuantities})`.
4. Return the created row.

### `UpdateLineItemQuantities(ctx, lineItemID, tenantID string, patch json.RawMessage) (store.LineItem, error)`
1. Fetch the line item with tenant scope: `store.GetLineItem(ctx, store.GetLineItemParams{ID: lineItemID, TenantID: tenantID})`. Return `ErrNotFound` if not found or wrong tenant.
2. Call `store.UpdateLineItemQuantities(ctx, store.UpdateLineItemQuantitiesParams{ID: lineItemID, RoomQuantities: patch})`.
3. Return the updated row.

### `DeleteLineItem(ctx, lineItemID, tenantID string) error`
1. Fetch the line item with tenant scope to confirm it belongs to this tenant. Return `ErrNotFound` if not.
2. Call `store.DeleteLineItem(ctx, lineItemID)`.

**Sentinel errors** (reuse or extend `internal/service/errors.go`):

```go
var (
    ErrNotFound    = errors.New("not found")
    ErrValidation  = errors.New("validation error")
)
```

---

## Handler Layer — `internal/handler/line_item.go`

**Package:** `package handler`

One handler struct for all line item endpoints.

```go
type LineItemHandler struct {
    svc *service.LineItemService
}

func NewLineItemHandler(svc *service.LineItemService) *LineItemHandler {
    return &LineItemHandler{svc: svc}
}
```

### Error mapping
| Service error | HTTP status |
|---|---|
| `ErrNotFound` | 404 |
| `ErrValidation` | 400 |
| any other error | 500 |

### `GET /jobs/:id/line-items`
```
Response: 200 [ { "id": "...", "job_id": "...", "item_name": "...", "quantities": {...}, "created_at": "...", "updated_at": "..." }, ... ]
```
- Extract `tenantID` from context.
- Call `svc.ListLineItems(ctx, jobID, tenantID)`.
- Write `200` with a JSON array. Return `[]` (not null) when no items exist.

### `POST /jobs/:id/line-items`
Request body:
```json
{ "item_name": "Drywall", "quantities": { "room-uuid-1": "24 SF" } }
```
- Decode request body.
- Call `svc.CreateLineItem(ctx, jobID, tenantID, itemName, roomQuantities)`.
- On `ErrNotFound`, write `404`.
- On `ErrValidation`, write `400` with `{"error": "..."}`.
- On success, write `201` with the created line item.

### `PATCH /line-items/:id`
Request body: a partial `quantities` map:
```json
{ "room-uuid-2": "12 LF" }
```
- Read raw request body as `json.RawMessage`.
- Validate it is valid JSON.
- Call `svc.UpdateLineItemQuantities(ctx, lineItemID, tenantID, patch)`.
- On `ErrNotFound`, write `404`.
- On success, write `200` with the updated line item.

The merge happens in the store via `quantities || $2::jsonb`. Existing room entries not present in the patch are preserved.

### `DELETE /line-items/:id`
```
Response: 204 No Content
```
- Call `svc.DeleteLineItem(ctx, lineItemID, tenantID)`.
- On `ErrNotFound`, write `404`.
- On success, write `204`.

---

## Route Registration

Add to the protected group in `cmd/api/main.go`:

```go
lineItemSvc := service.NewLineItemService(queries)
lineItemHandler := handler.NewLineItemHandler(lineItemSvc)

api.GET("/jobs/:id/line-items", lineItemHandler.List)
api.POST("/jobs/:id/line-items", lineItemHandler.Create)
api.PATCH("/line-items/:id", lineItemHandler.UpdateQuantities)
api.DELETE("/line-items/:id", lineItemHandler.Delete)
```

`api` is the Echo group at `/api/v1` with the auth middleware already attached (established in task 5). Note Echo uses `:id` param syntax, not `{id}`.

---

## Verification
- [ ] `go build ./...` succeeds after adding the service and handler files
- [ ] `GET /jobs/:id/line-items` returns `[]` when no line items exist (not null)
- [ ] `POST /jobs/:id/line-items` with a valid body returns 201 and a persisted row
- [ ] `POST /jobs/:id/line-items` with an empty `item_name` returns 400
- [ ] `POST /jobs/:id/line-items` for a job belonging to a different tenant returns 404
- [ ] `PATCH /line-items/:id` with a partial `quantities` map merges correctly — existing room entries not in the patch are preserved (verify in DB: `SELECT quantities FROM line_items WHERE id = $id`)
- [ ] `PATCH /line-items/:id` with malformed JSON returns 400
- [ ] `PATCH /line-items/:id` for a line item belonging to a different tenant returns 404
- [ ] `DELETE /line-items/:id` returns 204 and removes the row
- [ ] `DELETE /line-items/:id` for a line item belonging to a different tenant returns 404
