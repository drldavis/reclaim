# Plan: Task 8 — PDF Templates and Gotenberg Integration

## Context
Tasks 5–7 established the DB access layer, R2 photo flow, and document type definitions. The repo now has `internal/store/` (sqlc-generated), `internal/service/`, `internal/handler/`, and stub packages at `internal/pdf/` and `internal/templates/`. This task fills those two stubs and wires up packet generation.

The goal is a synchronous `POST /jobs/{id}/generate-packet` endpoint that:
1. Queries all job data (job record, tasks, confirmed photos, documents)
2. Renders HTML via Go's `html/template` package
3. Sends rendered HTML to Gotenberg's Chromium converter
4. Stores the resulting PDF in R2 under `packets/{tenant_id}/{job_id}/{packet_id}.pdf`
5. Inserts a `submission_packets` row and returns the packet ID

A companion `GET /packets/{id}` returns packet status and a fresh presigned GET URL.

---

## Step 1 — HTML Templates (`internal/templates/`)

Replace the `doc.go` placeholder. The package uses `//go:embed` to bake all templates into the binary at compile time.

### `internal/templates/templates.go`

```go
package templates

import (
    "embed"
    "html/template"
)

//go:embed *.html
var files embed.FS

// All is the parsed template set. Templates are named by their filename (e.g. "cover_page.html").
var All = template.Must(template.ParseFS(files, "*.html"))
```

All six template files live alongside this file in `internal/templates/`.

---

### `internal/templates/cover_page.html`

Renders job-level metadata. The template data type is defined in the service layer as `CoverPageData`.

Fields to render:
- Insured name, address (street, city, state, zip)
- Claim number, policy number
- Date of loss
- Adjuster name
- Date packet generated (injected at render time)
- Tenant / company name

Structure: a styled header block, then a two-column key/value table. No `page-break-after` — this is the first section; the next template's wrapper adds the break before itself.

```html
<!DOCTYPE html>
<html>
<head><meta charset="UTF-8"><style>
  body { font-family: Arial, sans-serif; margin: 40px; }
  h1   { font-size: 24px; }
  table { border-collapse: collapse; width: 100%; margin-top: 20px; }
  td   { padding: 6px 10px; border: 1px solid #ccc; }
  td:first-child { font-weight: bold; width: 200px; }
</style></head>
<body>
  <h1>Reclaim — Loss Documentation Packet</h1>
  <p>Generated: {{.GeneratedAt}}</p>
  <table>
    <tr><td>Insured</td><td>{{.InsuredName}}</td></tr>
    <tr><td>Address</td><td>{{.Address}}</td></tr>
    <tr><td>Claim #</td><td>{{.ClaimNumber}}</td></tr>
    <tr><td>Policy #</td><td>{{.PolicyNumber}}</td></tr>
    <tr><td>Date of Loss</td><td>{{.DateOfLoss}}</td></tr>
    <tr><td>Adjuster</td><td>{{.AdjusterName}}</td></tr>
    <tr><td>Company</td><td>{{.TenantName}}</td></tr>
  </table>
</body>
</html>
```

---

### `internal/templates/daily_log.html`

Rendered from `DailyLogData` (defined in task 7). Wrap in a `page-break` div so each document section starts on a new page.

```html
<!DOCTYPE html>
<html>
<head><meta charset="UTF-8"><style>
  body { font-family: Arial, sans-serif; margin: 40px; }
  .section { break-before: page; }
  table { border-collapse: collapse; width: 100%; margin-top: 16px; }
  th, td { border: 1px solid #ccc; padding: 6px 10px; text-align: left; }
  th { background: #f0f0f0; }
</style></head>
<body>
<div class="section">
  <h2>Daily Log</h2>
  {{if .WhatHappened}}<p><strong>What Happened:</strong> {{.WhatHappened}}</p>{{end}}

  {{if .HumidityReadings}}
  <h3>Humidity Readings</h3>
  <table>
    <thead>
      <tr><th>Date</th><th>Location</th><th>RH (%)</th><th>Temp (°F)</th><th>GPP</th></tr>
    </thead>
    <tbody>
      {{range .HumidityReadings}}
      <tr>
        <td>{{.Date}}</td>
        <td>{{.Location}}</td>
        <td>{{.RH}}</td>
        <td>{{.Temp}}</td>
        <td>{{.GPP}}</td>
      </tr>
      {{end}}
    </tbody>
  </table>
  {{end}}

  {{if .DailyNotes}}
  <h3>Daily Notes</h3>
  <table>
    <thead>
      <tr><th>Date</th><th>Techs</th><th>After Hours</th><th>Activity</th><th>Start</th><th>End</th><th>Initials</th></tr>
    </thead>
    <tbody>
      {{range .DailyNotes}}
      <tr>
        <td>{{.Date}}</td>
        <td>{{.TechCount}}</td>
        <td>{{if .AfterHours}}Yes{{else}}No{{end}}</td>
        <td>{{.Activity}}</td>
        <td>{{.StartTime}}</td>
        <td>{{.EndTime}}</td>
        <td>{{.CustomerInitials}}</td>
      </tr>
      {{end}}
    </tbody>
  </table>
  {{end}}
</div>
</body>
</html>
```

---

### `internal/templates/demo_sheet.html`

Rendered from `DemoSheetRenderData` (defined in `data.go` below). Room column headers come from `jobs.rooms`; each row is a demolished item with per-room quantities. The service layer assembles this struct before rendering.

```html
<!DOCTYPE html>
<html>
<head><meta charset="UTF-8"><style>
  body { font-family: Arial, sans-serif; margin: 40px; }
  .section { break-before: page; }
  table { border-collapse: collapse; width: 100%; margin-top: 16px; }
  th, td { border: 1px solid #ccc; padding: 6px 8px; text-align: left; font-size: 12px; }
  th { background: #f0f0f0; }
</style></head>
<body>
<div class="section">
  <h2>Demo Sheet</h2>
  <table>
    <thead>
      <tr>
        <th>Item</th>
        {{range .RoomNames}}<th>{{.}}</th>{{end}}
      </tr>
    </thead>
    <tbody>
      {{range .LineItems}}
      <tr>
        <td>{{.ItemName}}</td>
        {{range .Rooms}}<td>{{.Quantity}}</td>{{end}}
      </tr>
      {{end}}
    </tbody>
  </table>
</div>
</body>
</html>
```

---

### `internal/templates/moisture_point.html`

Rendered from `MoisturePointData`. One table per labeled point (e.g., a wall location), with its readings as rows — matching the nested `Points[].Readings` structure from task 7.

```html
<!DOCTYPE html>
<html>
<head><meta charset="UTF-8"><style>
  body { font-family: Arial, sans-serif; margin: 40px; }
  .section { break-before: page; }
  .point { margin-top: 24px; }
  table { border-collapse: collapse; width: 100%; margin-top: 8px; }
  th, td { border: 1px solid #ccc; padding: 6px 10px; text-align: left; }
  th { background: #f0f0f0; }
</style></head>
<body>
<div class="section">
  <h2>Moisture Point Log</h2>
  {{range .Points}}
  <div class="point">
    <h3>{{.Label}}</h3>
    <table>
      <thead>
        <tr><th>Date</th><th>Material</th><th>Moisture (%)</th></tr>
      </thead>
      <tbody>
        {{range .Readings}}
        <tr>
          <td>{{.Date}}</td>
          <td>{{.Material}}</td>
          <td>{{.MoisturePct}}</td>
        </tr>
        {{end}}
      </tbody>
    </table>
  </div>
  {{end}}
</div>
</body>
</html>
```

---

### `internal/templates/equipment_log.html`

Rendered from `EquipmentLogData`. Columns match the `EquipmentEntry` struct from task 7 (`Type`, `Room`, `DateSet`, `DatePickedUp`). Daily check count is derived from the `DailyChecks` slice length.

```html
<!DOCTYPE html>
<html>
<head><meta charset="UTF-8"><style>
  body { font-family: Arial, sans-serif; margin: 40px; }
  .section { break-before: page; }
  table { border-collapse: collapse; width: 100%; margin-top: 16px; }
  th, td { border: 1px solid #ccc; padding: 6px 10px; text-align: left; }
  th { background: #f0f0f0; }
</style></head>
<body>
<div class="section">
  <h2>Equipment Log</h2>
  <table>
    <thead>
      <tr><th>Type</th><th>Room</th><th>Date Set</th><th>Date Picked Up</th><th>Daily Checks</th></tr>
    </thead>
    <tbody>
      {{range .Equipment}}
      <tr>
        <td>{{.Type}}</td>
        <td>{{.Room}}</td>
        <td>{{.DateSet}}</td>
        <td>{{.DatePickedUp}}</td>
        <td>{{len .DailyChecks}}</td>
      </tr>
      {{end}}
    </tbody>
  </table>
</div>
</body>
</html>
```

---

### `internal/templates/task_photos.html`

One section per task. Photos are embedded as `<img src="...">` pointing at short-lived presigned GET URLs (fetched from R2 before rendering). Gotenberg's Chromium renderer will fetch each URL when converting the HTML.

```html
<!DOCTYPE html>
<html>
<head><meta charset="UTF-8"><style>
  body { font-family: Arial, sans-serif; margin: 40px; }
  .task-section { break-before: page; }
  .photo-grid { display: flex; flex-wrap: wrap; gap: 12px; margin-top: 16px; }
  .photo-grid img { width: 280px; height: 210px; object-fit: cover; border: 1px solid #ccc; }
  .photo-caption { font-size: 11px; color: #555; margin-top: 4px; }
</style></head>
<body>
{{range .Tasks}}
<div class="task-section">
  <h2>{{.TaskType}}</h2>
  <p><strong>Location:</strong> {{.Location}}</p>
  <p><strong>Signed off by:</strong> {{if .SignedOffBy}}{{.SignedOffBy}} on {{.SignedOffAt}}{{else}}Not signed off{{end}}</p>
  <div class="photo-grid">
    {{range .Photos}}
    <div>
      <img src="{{.PresignedURL}}" alt="{{.Caption}}">
      <div class="photo-caption">{{.Caption}}</div>
    </div>
    {{end}}
  </div>
</div>
{{end}}
</body>
</html>
```

---

## Step 2 — Template Data Types (`internal/templates/data.go`)

Define Go structs that the service layer passes to each template. These should mirror the rendering needs above. Place them in the `templates` package so the service imports one package for both the template set and the data types.

```go
package templates

type CoverPageData struct {
    InsuredName  string
    Address      string
    ClaimNumber  string
    PolicyNumber string
    DateOfLoss   string
    AdjusterName string
    TenantName   string
    GeneratedAt  string // formatted time string
}

type TaskPhotoEntry struct {
    PresignedURL string
    Caption      string
}

type TaskSection struct {
    TaskType    string
    Location    string
    SignedOffBy string
    SignedOffAt string
    Photos      []TaskPhotoEntry
}

type TaskPhotosData struct {
    Tasks []TaskSection
}

// DemoSheetRenderData is the template-specific type for demo_sheet.html.
// It combines DemoSheetData's line items with room names sourced from jobs.rooms,
// which are needed for column headers. The service layer assembles this before rendering.
type DemoSheetRenderData struct {
    RoomNames []string         // display names of rooms, in column order
    LineItems []DemoSheetLine  // one row per demolished item
}

type DemoSheetLine struct {
    ItemName string
    Rooms    []DemoSheetRoomQty // parallel to RoomNames; index matches column
}

type DemoSheetRoomQty struct {
    Quantity string
}
```

Document data types (`DailyLogData`, `MoisturePointData`, `EquipmentLogData`) were defined in task 7 — import them from `internal/document` rather than redefining them here. `DemoSheetData` from task 7 is the input the service receives; it is transformed into `DemoSheetRenderData` before template execution so that room names (from `jobs.rooms`) can be used as column headers.

---

## Step 3 — Gotenberg Client (`internal/pdf/client.go`)

Replace the `doc.go` placeholder.

### Interface

```go
package pdf

import "context"

// Client converts HTML to a PDF and returns the raw bytes.
type Client interface {
    ConvertHTML(ctx context.Context, html string) ([]byte, error)
}
```

### Implementation

```go
package pdf

import (
    "bytes"
    "context"
    "fmt"
    "io"
    "mime/multipart"
    "net/http"
)

type gotenbergClient struct {
    baseURL    string
    httpClient *http.Client
}

// NewGotenbergClient returns a Client backed by a Gotenberg instance at baseURL.
// baseURL is the value of the GOTENBERG_URL env var (e.g. "http://localhost:3000").
func NewGotenbergClient(baseURL string) Client {
    return &gotenbergClient{
        baseURL:    baseURL,
        httpClient: &http.Client{Timeout: 60 * time.Second},
    }
}

func (c *gotenbergClient) ConvertHTML(ctx context.Context, html string) ([]byte, error) {
    var body bytes.Buffer
    mw := multipart.NewWriter(&body)

    part, err := mw.CreateFormFile("index.html", "index.html")
    if err != nil {
        return nil, fmt.Errorf("pdf: create form file: %w", err)
    }
    if _, err := io.WriteString(part, html); err != nil {
        return nil, fmt.Errorf("pdf: write html: %w", err)
    }
    mw.Close()

    req, err := http.NewRequestWithContext(ctx, http.MethodPost,
        c.baseURL+"/forms/chromium/convert/html", &body)
    if err != nil {
        return nil, fmt.Errorf("pdf: build request: %w", err)
    }
    req.Header.Set("Content-Type", mw.FormDataContentType())

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return nil, fmt.Errorf("pdf: gotenberg request: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
        return nil, fmt.Errorf("pdf: gotenberg returned %d: %s", resp.StatusCode, msg)
    }

    return io.ReadAll(resp.Body)
}
```

Note: callers distinguish Gotenberg errors from API bugs by the error type/origin — the handler translates any error from `ConvertHTML` into HTTP 502.

---

## Step 4 — Packet Generation Service (`internal/service/packet.go`)

```go
package service

// GeneratePacketResult is returned from GeneratePacket.
type GeneratePacketResult struct {
    PacketID string
    Warnings []string
}
```

### `GeneratePacket(ctx, jobID, tenantID string) (GeneratePacketResult, error)` — flow

1. **Fetch job** — `store.GetJob(ctx, jobID)`. Return 404 if not found or tenant mismatch.
2. **Fetch tasks** — `store.ListTasksByJob(ctx, jobID)`.
3. **Check for unsigned tasks** — collect any task where `signed_off_at IS NULL`. If any exist, append a warning string per task (e.g. `"task <id> (<name>) is not signed off"`) to `result.Warnings`. Do not return an error.
4. **Fetch confirmed photos per task** — for each task, call `store.ListConfirmedPhotosByTask(ctx, taskID)`. For each photo, generate a presigned GET URL (15-min expiry) via the R2 client.
5. **Fetch documents** — `store.ListDocumentsByJob(ctx, jobID)`. Deserialize each document's `data` JSONB into the appropriate typed struct based on `doc_type`.
6. **Render templates** — execute each template in order, writing into a `strings.Builder`. Insert a `<div style="break-after:page"></div>` sentinel between sections (or rely on `break-before:page` in each template — pick one and be consistent; the template CSS above uses `break-before`, so no sentinel needed):
   - `cover_page.html` with `CoverPageData`
   - For each daily log document: `daily_log.html`
   - For each demo sheet document: `demo_sheet.html`
   - For each moisture point document: `moisture_point.html`
   - For each equipment log document: `equipment_log.html`
   - `task_photos.html` with `TaskPhotosData` (all tasks and their photos in one render pass)
7. **Call Gotenberg** — `pdfClient.ConvertHTML(ctx, combinedHTML)`. On error, return a sentinel error that the handler can detect to emit 502.
8. **Store PDF in R2** — object key: `packets/{tenantID}/{jobID}/{packetID}.pdf`. `packetID` is a new UUID generated before the upload.
9. **Insert `submission_packets` row** — `store.InsertSubmissionPacket(ctx, ...)` with `job_id`, `generated_by = userID`, `r2_object_key`. No `tenant_id` or `status` column exists on this table — tenant scoping is inherited through `job_id → jobs.tenant_id`.
10. **Return** `GeneratePacketResult{PacketID: packetID, Warnings: warnings}`.

Define a typed error for Gotenberg failures so the handler can switch on it:

```go
// ErrGotenberg is returned when the Gotenberg service returns a non-200 response.
// Handlers should map this to HTTP 502.
type ErrGotenberg struct {
    Msg string
}

func (e *ErrGotenberg) Error() string {
    return "gotenberg: " + e.Msg
}
```

Wrap step 7 errors as `&ErrGotenberg{Msg: err.Error()}`.

---

## Step 5 — HTTP Handlers (`internal/handler/packets.go`)

### `POST /jobs/{id}/generate-packet`

```
Route:   POST /jobs/{id}/generate-packet
Auth:    required (tenantID from context)
Returns: 200 on success, 404 if job not found, 502 if Gotenberg fails, 500 otherwise
```

Response body (success):

```json
{
  "packet_id": "uuid",
  "warnings": []
}
```

`warnings` is always present; it is an empty array when all tasks are signed off. Handler logic:

```go
result, err := packetSvc.GeneratePacket(ctx, jobID, tenantID)
if err != nil {
    var ge *service.ErrGotenberg
    if errors.As(err, &ge) {
        writeError(w, http.StatusBadGateway, "PDF generation failed: "+ge.Msg)
        return
    }
    writeError(w, http.StatusInternalServerError, "internal error")
    return
}
writeJSON(w, http.StatusOK, map[string]any{
    "packet_id": result.PacketID,
    "warnings":  result.Warnings,
})
```

### `GET /packets/{id}`

```
Route:   GET /packets/{id}
Auth:    required
Returns: 200 with packet status and presigned URL, 404 if not found or tenant mismatch
```

Response body:

```json
{
  "packet_id": "uuid",
  "status":     "complete",
  "url":        "https://r2.cloudflarestorage.com/...?presigned..."
}
```

Implementation:
1. `store.GetSubmissionPacket(ctx, packetID)` returns the packet row. The generated query should join through `jobs` to verify `jobs.tenant_id = tenantID` — return 404 if not found or tenant mismatch. (The `submission_packets` table has no `tenant_id` column; scoping is via the `job_id → jobs.tenant_id` join.)
2. Generate a presigned GET URL for the packet's `r2_object_key` (15-min expiry) via the R2 client.
3. Return the packet ID, `"complete"` as the hardcoded status (all packets are synchronous for MVP), and the URL.

---

## Step 6 — Route Registration (`cmd/api/main.go`)

Add the two new routes inside the protected group:

```go
r.Post("/jobs/{id}/generate-packet", handler.GeneratePacket(packetSvc))
r.Get("/packets/{id}", handler.GetPacket(packetSvc, r2Client))
```

Wire `NewGotenbergClient(os.Getenv("GOTENBERG_URL"))` in `main.go` and pass it to the packet service constructor.

---

## Verification

- [ ] `go build ./...` succeeds after adding the template files and new Go files
- [ ] `internal/templates/templates.go` compiles with `//go:embed *.html` and all six `.html` files present
- [ ] `POST /jobs/{id}/generate-packet` with a fully signed-off job returns `{"packet_id":"...","warnings":[]}` and HTTP 200
- [ ] The presigned URL from `GET /packets/{id}` returns a valid PDF when fetched in a browser or with `curl`
- [ ] The generated PDF contains sections in the correct order: cover page → daily logs → demo sheets → moisture points → equipment logs → task photos
- [ ] `POST /jobs/{id}/generate-packet` with at least one unsigned task returns HTTP 200 with a non-empty `warnings` array and still generates the PDF
- [ ] When Gotenberg is stopped and `POST /jobs/{id}/generate-packet` is called, the response is HTTP 502 (not 500)
- [ ] `GET /packets/{id}` with a packet belonging to a different tenant returns 404
- [ ] The PDF is stored in R2 at the correct key path: `packets/{tenant_id}/{job_id}/{packet_id}.pdf`
