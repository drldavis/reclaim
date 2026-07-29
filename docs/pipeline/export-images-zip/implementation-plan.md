# Implementation Plan — Export Images to Zip

- **Ticket**: [REC-10](https://linear.app/reclaimconstruction/issue/REC-10/export-images-to-zip)
- **Slug**: `export-images-zip`
- **Requirements**: `docs/pipeline/export-images-zip/requirements.md` (read it first —
  FR/NFR numbers below refer to it)
- **Branch**: `REC-10`

## Goal & non-goals

**Goal.** Ship a per-job photo export: a streamed zip with one folder per room, an
export control on the job detail screen, and a room-deletion cascade so deleting a
room deletes its photos.

**Non-goals.** No migration, no persisted zip, no new domain entity. No upload
quota or rate limiting (that is REC-25). No change to photo capture or display.

## Architecture decisions settled in this stage

1. **Export lives on the existing `ImageService`**, with its methods in a new file
   `internal/service/image_export.go` (same package, same type) so `image.go` does not
   bloat.
2. **Split into two methods** — `PrepareExport` does all validation, grouping, and
   naming and returns a plan; `WriteExportZip` is thin I/O. This puts every naming
   rule under unit test without touching an object store, and keeps transport separate
   from state and presentation.
3. **No database transaction for the room-delete cascade.** Ordering is the safety
   mechanism instead — see Step 6.
4. **A separate JSON endpoint** (`export-status`) carries the photo count for UI
   gating and, on demand, the pending count for the confirmation dialog's wording — so
   the zip endpoint stays a pure byte stream. See Step 5.

Note that `PrepareExport` and `WriteExportZip` are two methods behind **one** endpoint,
not two endpoints. The split is forced: HTTP requires headers before body bytes, and
`Content-Disposition` carries the filename that the same logic produces — so the naming
must be computed before streaming begins, and the service cannot write the header
itself without pulling `echo.Context` into the service layer.

## Ordered steps

### Step 1 — Add `Get` to the object store

**File:** `internal/objectstore/r2.go`

Add a method mirroring `Head`'s error normalization:

```go
// Get returns the object's body for streaming. The caller MUST close the
// returned ReadCloser. A missing key is normalized to ErrObjectNotFound.
func (c *Client) Get(ctx context.Context, key string) (io.ReadCloser, error)
```

Use `c.s3.GetObject`. Normalize a 404 to `ErrObjectNotFound` using
`smithyhttp.ResponseError`, exactly as `Head` does at `r2.go:129`.

### Step 2 — Add the store queries

**File:** `db/queries/images.sql`

```sql
-- name: CountCompleteImagesByJob :one
SELECT COUNT(*) FROM images
WHERE job_id = $1 AND tenant_id = $2 AND upload_status = 'COMPLETE';

-- name: CountRecentPendingImagesByJob :one
SELECT COUNT(*) FROM images
WHERE job_id = $1 AND tenant_id = $2
  AND upload_status = 'PENDING'
  AND created_at > $3;

-- name: DeleteImagesByRoom :many
DELETE FROM images
WHERE job_id = $1 AND tenant_id = $2 AND room_id = $3
RETURNING object_key;
```

`created_at > $3` (strictly greater), not `>=`: FR-13 says rows *at or past* the TTL
must not block, so a row created exactly at the cutoff is treated as abandoned.

`DeleteImagesByRoom` is deliberately **not** scoped by `upload_status` — it removes
PENDING rows for the room too. **Accepted tradeoff:** if such an upload later lands in
R2, the object becomes permanently unreachable, because the reconciler works from rows
and there is no longer a row to find. Leaving PENDING rows behind would be worse: the
reconciler could recover one into COMPLETE hours later and a deleted room's photo
would resurface in the export's `Unassigned` folder. Bounded R2 garbage beats a
deleted photo reappearing in a carrier packet.

Then run `sqlc generate`, which regenerates `internal/store/images.sql.go`. Do not
hand-edit generated files.

### Step 3 — `PrepareExport` (all logic, no I/O)

**File:** `internal/service/image_export.go` (new)

Add to the `ImageObjectStore` interface in `image.go`:
`Get(ctx context.Context, key string) (io.ReadCloser, error)`.

Add to the `imageStore` interface in `image.go`: `CountRecentPendingImagesByJob` and
`CountCompleteImagesByJob`.

```go
type ExportEntry struct {
    ObjectKey string // R2 key to stream from
    ZipPath   string // e.g. "Kitchen (2)/Kitchen (2)-03.jpg"
}

type ExportPlan struct {
    Filename string        // e.g. "John Smith-images.zip"
    Entries  []ExportEntry
}

// PendingUploadsError reports uploads still in flight. Wraps ErrConflict.
type PendingUploadsError struct{ Count int }
func (e *PendingUploadsError) Error() string { ... }
func (e *PendingUploadsError) Unwrap() error { return ErrConflict }

func (s *ImageService) PrepareExport(
    ctx context.Context, tenantID, jobID string, acknowledgePending bool,
) (*ExportPlan, error)
```

`PrepareExport` sequence:

1. Parse tenant and job UUIDs; invalid → `ErrNotFound` (match existing style).
2. `GetJob` scoped by tenant; `pgx.ErrNoRows` → `ErrNotFound` (NFR-3).
3. If `!acknowledgePending`, call `CountRecentPendingImagesByJob` with cutoff
   `time.Now().UTC().Add(-imageUploadPresignTTL)`. Non-zero → return
   `&PendingUploadsError{Count: n}` (FR-11, FR-13).
4. `ListImagesByJob` (already filters to COMPLETE, ordered by `created_at` — FR-9).
5. Zero images → `ErrValidation` "job has no photos to export" (FR-2 backstop).
6. Unmarshal `job.Rooms` into `[]struct{ ID, Name string }`.
7. Build folder names (below), then entries.

**Folder naming (FR-5, FR-6, FR-8, FR-10).** The three rules below are order-dependent
and MUST be applied in exactly this sequence — applying them in any other order
produces wrong output that the tests in this plan are written to catch:

1. **Bucket.** Group images by `room_id`. Buckets are ordered by the room's position in
   the JSONB array (insertion order — this is what makes suffixes stable). Any image
   whose `room_id` matches no room — including the `"job"` sentinel — goes into a
   single orphan bucket that is **always ordered last**, after every real room,
   regardless of its name.
2. **Drop empties.** Remove every bucket with zero images (FR-5). **This happens
   before disambiguation.** Otherwise a job with rooms `[Kitchen (no photos),
   Kitchen (3 photos)]` yields a zip whose only folder is `Kitchen (2)` — and a
   carrier receiving a lone `Kitchen (2)` reasonably concludes a `Kitchen` folder went
   missing. Dropping first correctly yields `Kitchen`.
3. **Sanitize, then disambiguate.** Base name = `sanitize(room.Name)`, or the literal
   `Unassigned` for the orphan bucket. Walk the surviving buckets in order; if a base
   name has already been used, append ` (2)`, ` (3)`, … Because the orphan bucket is
   always last (rule 1), a real room named "Unassigned" keeps the plain name and the
   orphan bucket becomes `Unassigned (2)` — never the reverse.

   **The uniqueness check must be on the FINAL name, not the base name.** Keep
   incrementing until the produced name is genuinely unused, and record every produced
   name as taken. Checking only the base allows a generated suffix to collide with a
   real room name: rooms `Kitchen`, `Kitchen`, `Kitchen (2)` otherwise yield folders
   `Kitchen`, `Kitchen (2)`, and `Kitchen (2)` — two distinct rooms merged into one
   folder, which FR-6 explicitly forbids.

**`sanitize(name string) string` (FR-10)** — steps in this order:

1. Replace each of `/ \ : * ? " < > |` and control chars `0x00–0x1F` with `_`.
2. **Truncate to 60 runes** — iterate runes (or use `[]rune`), never slice bytes.
   `s[:60]` on a Go string cuts bytes and will split a multibyte rune, producing an
   entry name that is invalid UTF-8 (zip flag bit 11 declares UTF-8).
3. **Then** trim leading/trailing whitespace and `.` characters. Trimming must come
   **after** truncation: truncating first can expose a trailing space or dot, and
   Windows Explorer's built-in extractor rejects or mangles path components ending in
   either — the carrier cannot open the folder.
4. If the result is empty, let the caller choose a context-specific fallback.
   Room folders use `"Unnamed Room"`; job filenames use the job ID fallback.

**Entry naming (FR-7):**

- Within each bucket, images stay in `created_at` order.
- `ZipPath = fmt.Sprintf("%s/%s-%02d%s", folder, folder, i+1, ext)` with `i` 0-based.
  `%02d` gives `01`–`09`, then `10`+ naturally.
- `ext` comes from `allowedImageContentTypes` (already maps `image/jpeg`→`.jpg`,
  `image/png`→`.png`). If a content type is somehow unmapped, fall back to
  `filepath.Ext(img.ObjectKey)`.

**Zip filename (FR-4, assumption 10):**

- `raw := strings.TrimSpace(first + " " + last)`.
- **Treat `raw` as nameless if it contains no letters or digits** (scan with
  `unicode.IsLetter` / `unicode.IsDigit`). This covers the empty string and every
  meaningless input — `...`, `///`, `___`, `***` — in one rule.

  This check is necessary because `sanitize` alone does not identify these. `...`
  happens to sanitize to empty (dots are trimmed), but `///` becomes `___` (slashes are
  replaced with `_`, and underscores are not trimmed), which would otherwise export as
  `___-images.zip`. Assumption 10 prefers a traceable name for a nameless job, and
  `___-images.zip` is neither traceable nor a name.

- **Apply this check on the filename path only — do NOT change `sanitize`.** That
  function is shared with room-folder naming, where a room named `///` becoming folder
  `___` is perfectly acceptable: a folder only has to be valid and distinct, and it has
  no better alternative available. The zip filename does have one (the job UUID), which
  is why only it asks whether the input is a real name.

- If `raw` has at least one letter or digit → `sanitize(raw) + "-images.zip"`.
- Otherwise → `"job-" + jobUUID[:8] + "-images.zip"`.

### Step 4 — `WriteExportZip` (thin I/O)

**File:** `internal/service/image_export.go`

```go
func (s *ImageService) WriteExportZip(ctx context.Context, plan *ExportPlan, w io.Writer) error
```

- `zw := zip.NewWriter(w)`.
- For each entry, create the header with **`Method: zip.Store`** (NFR-2 — JPEG/PNG are
  already compressed).
- **Body handling is the critical part (see Edge cases):** fetch and copy each object
  inside a small helper function so its `defer body.Close()` fires per object.
  **Never `defer` inside the loop** — on a 300-photo job that would hold 300
  connections open until the function returns.
- On any per-object error: return it immediately (the helper has already closed that
  body). Do **not** call `zw.Close()`.
- Only on full success: `return zw.Close()`.

### Step 5 — Handlers and routes

**File:** `internal/handler/image.go`

```go
func (h *ImageHandler) ExportStatus(c echo.Context) error
func (h *ImageHandler) ExportZip(c echo.Context) error
```

`ExportStatus` — calls a small `ImageService.ExportStatus(ctx, tenantID, jobID)`
returning `{photo_count, pending_count}` (both COUNT queries from Step 2, pending using
the same 15-minute cutoff). Returns `200` with
`{"photo_count": N, "pending_count": M}`. Errors via `mapServiceError`.

**`pending_count` is NOT a gate.** The download's 409 remains the sole authority on
whether uploads are in flight (Step 8). This field exists only to populate the
confirmation dialog's message *after* a 409 has already been received, because the
409's own JSON body is unreachable on the client: `File.downloadFileAsync` rejects
with the status code alone and discards the response body and headers on both
platforms (`ios/FileSystemModule.swift:82`,
`android/.../FileSystemModule.kt:74`). Mobile must never read `pending_count` to decide
*whether* to warn — only to say how many. Doing otherwise reintroduces the stale-count
bug this plan already fixed once.

`ExportStatus` **must `GetJob` scoped by tenant first** and return `ErrNotFound` if it
misses, exactly as `PrepareExport` does. Without it a job id from another tenant
returns `200 {0,0}` instead of `404`. No data leaks either way (the counts are
tenant-scoped), but the endpoint should not claim a job exists when it does not.

`ExportZip`:

1. `acknowledge := c.QueryParam("acknowledge_pending") == "true"`.
2. `plan, err := h.svc.PrepareExport(...)`.
3. On error, **check the pending case first** — `mapServiceError` renders `ErrConflict`
   as `{"message": ...}` with no room for a count:
   ```go
   var pending *service.PendingUploadsError
   if errors.As(err, &pending) {
       return c.JSON(http.StatusConflict, map[string]any{
           "error": "pending_uploads", "pending_count": pending.Count,
       })
   }
   return mapServiceError(c, err)
   ```
4. Set headers **before any body bytes**:
   - `Content-Type: application/zip`
   - `Content-Disposition: attachment; filename="..."` — the filename may contain
     spaces and non-ASCII, so quote it and also emit `filename*=UTF-8''<pct-encoded>`.
     **This header is load-bearing, not cosmetic:** it is what actually names the file
     the user shares (see Step 7).
5. `c.Response().WriteHeader(http.StatusOK)`, then
   `h.svc.WriteExportZip(ctx, plan, c.Response())`.
6. On a `WriteExportZip` error: log it with job/tenant/key context, then
   **`panic(http.ErrAbortHandler)`**.

   **Why a panic and not `return nil`.** Abandoning the zip without `Close()` corrupts
   the *archive*, but that alone is not enough: returning `nil` lets `net/http`'s
   `finishRequest` write the terminating `0\r\n\r\n` chunk, so the client receives a
   well-formed, complete 200 response. `downloadFileAsync` resolves, `shareAsync`
   fires, and the contractor emails a corrupt archive to the carrier with no error
   surfacing anywhere. `http.ErrAbortHandler` is the standard library's sentinel for
   exactly this: Echo v4.15.1's Recover middleware deliberately re-panics on it
   (`middleware/recover.go:87-89`) and `net/http` then closes the connection **without**
   the terminating chunk, so the client's download rejects. The integration harness's
   `buildApp` does not install Recover, so `net/http`'s own handling applies there —
   same outcome.

   Do not return the error into Echo's error handler: the status is already committed
   and Echo would attempt a second write.

**Files:** `cmd/api/main.go` — register alongside the existing image routes
(~line 176-179):

```go
api.GET("/jobs/:jobId/images/export-status", imageHandler.ExportStatus)
api.GET("/jobs/:jobId/images.zip", imageHandler.ExportZip)
```

`images.zip` is a distinct static segment so it cannot collide with `/images`. Use
`:jobId` to match the sibling image routes.

**AND `internal/integration/api_test.go`** — `buildApp` (line ~207) is a **second,
independent route registry** that constructs its own services and registers every
route. Add both routes there too. Integration tests 22–24 hit these paths and will
404 otherwise. This file is behind `//go:build integration`, so a miss here passes
`go build ./...`, `go vet ./...`, and `go test ./...` and only fails on the tagged
run.

### Step 6 — Room-deletion cascade (FR-14)

**File:** `internal/service/job.go`

`JobService` today is `struct { q *store.Queries }` with `NewJobService(q)`
(`job.go:15-21`). It needs **two** dependency changes, not one.

**6a — Add a narrow object-store dependency:**

```go
// JobImageObjectStore deletes stored objects for images removed with a room.
type JobImageObjectStore interface {
    Delete(ctx context.Context, key string) error
}
```

**6b — Extract a store interface so the cascade is testable.** `JobService` holds a
*concrete* `*store.Queries`, unlike `ImageService`, which takes the `imageStore`
interface precisely so it can be faked. Tests 19–21 require injecting a store whose
`DeleteImagesByRoom` fails, which is impossible against the concrete type. Introduce a
`jobStore` interface in the same style as `imageStore` (`image.go:41-50`), covering the
methods `JobService` already calls plus `DeleteImagesByRoom`, and have `JobService`
hold that.

This is the pattern `ImageService` already establishes, so it is consistency rather
than a new abstraction — and the ordering guarantee in this step is the single most
important behavior in the ticket to hold under regression.

**Update both wiring sites** for the changed `NewJobService` signature:

- `cmd/api/main.go` — pass the existing `r2Client`.
- `internal/integration/api_test.go:220` — `service.NewJobService(queries)`. **This
  will not compile after 6a.** It is behind `//go:build integration`, so the plan's
  `go build ./...` / `go vet ./...` / `go test ./...` gates all pass green and only the
  tagged run catches it.

Rewrite `RemoveRoom` (currently `job.go:211`) to, **in this exact order**:

1. `s.q.RemoveRoom(...)` — remove the room from the JSONB (unchanged).
2. `s.q.DeleteImagesByRoom(...)` — delete that room's image rows, capturing the
   returned object keys. On error, **log and continue** — do not fail the request.
3. For each returned key, `s.objects.Delete(...)`; on error log and continue, matching
   `ImageService.Delete` at `image.go:268`.
4. Return the updated job.

**Why this order and why no transaction.** Deleting images first and then failing to
remove the room would destroy photos while the room still shows — data loss with no
visible cause. Removing the room first means any later failure leaves photos orphaned,
which is *exactly today's state* and is already handled gracefully by FR-8's
`Unassigned` folder. Ordering degrades safely into a case we have designed for, so
atomicity is not needed — and no service in this codebase currently opens a
transaction (`WithTx` exists but is unused, and the pool lives only in `main.go`).

### Step 7 — Mobile: authenticated download helper

**File:** `mobile/lib/api.ts`

`useApiClient()` exposes no raw token, and `mobile/CLAUDE.md` forbids reading Clerk
state directly when the client already handles it. Add a `downloadFile` method to the
returned object:

```ts
async function downloadFile(path: string, directory: Directory): Promise<File>
```

**The signature matters.** It takes a `Directory` and **returns** the resulting
`File` — it must not take a caller-named `File`. `Sharing.shareAsync(uri)` attaches
the file under its *local basename*, so a caller-chosen name is what the carrier
receives and every server-side FR-4/FR-10 naming rule is silently discarded. Passing a
directory makes the library derive the filename from the response headers:
`downloadFileAsync`'s docs state "If a directory is provided, the resulting filename
will be determined based on the response headers"
(`expo-file-system/build/ExpoFileSystem.types.d.ts:257`). That is what delivers FR-4
end to end. Note this differs deliberately from the PDF flow, which hardcodes
`demo-sheet-${id}.pdf` (`index.tsx:97`) — do not copy that pattern here.

Behavior:

- Mint a token via the existing `getAuthToken()`, then call
  `File.downloadFileAsync(`${BASE_URL}${path}`, directory, { headers: { Authorization: `Bearer ${token}` }, idempotent: true })`.
  `idempotent: true` is required, or a leftover file from a previous export rejects
  with `DestinationAlreadyExists`.
- **Non-2xx rejects** with an `UnableToDownload` error whose message includes the
  status code, and no file is created (`ExpoFileSystem.types.d.ts:260-263`).

  **Only the status code survives — the response body and headers are discarded** by
  the native implementations before JS sees them (iOS
  `ios/FileSystemModule.swift:82` builds the exception from `httpResponse.statusCode`
  alone and drops the temp file; Android `android/.../FileSystemModule.kt:74` throws at
  `response.code` and never reaches `response.body`). Do not attempt to read a JSON
  error body here; it is not available. This is why Step 8 fetches the pending count
  separately.

  Parse the status out of the message so callers can branch on `409`. **The two
  platforms format it differently** — iOS `"response has status 409"`, Android
  `"response has status: 409"` — so the parser must tolerate the optional colon.

- Mirror the existing 401-retry-once semantics: on a 401, re-mint with
  `{ skipCache: true }` and retry once, then throw `AuthError`.
- **Verify the header-derived filename on iOS** during implementation. If it is not
  honored, fall back to deriving the name from the `Content-Disposition` of a
  preceding lightweight request rather than naming the file client-side — the naming
  rules must stay on the server (FR-10).

### Step 8 — Mobile: export control

**File:** `mobile/lib/hooks/useJobExportStatus.ts` (new)

TanStack Query hook on key `['jobs', id, 'export-status']` calling
`GET /jobs/${id}/images/export-status`, typed
`{photo_count: number; pending_count: number}`. The hook is used **only** for FR-2
gating and the NFR-5 warning, both of which read `photo_count`. `pending_count` is read
only from a forced refetch in Step 8.2.

**File:** `mobile/app/(app)/jobs/[id]/index.tsx`

In the EXPORT section (~line 411-441), beside the PDF buttons:

- Render an "Export Photos" `Button` only when `photo_count > 0` (FR-2).
- When `photo_count >= 10`, show a line above the buttons: `Exporting N photos — this
  may take a few minutes.` (NFR-5).
- `handleExportPhotos`, modeled on `handleSharePdf` (`index.tsx:92`):

  **The server's 409 is the authority on pending uploads — not the cached count.**
  Do NOT send `acknowledge_pending=true` on the first attempt. The cached
  `export-status` query is necessarily stale: a PENDING row is created at *presign*
  time, while Step 10 invalidates on upload *success*, so a user who adds photos and
  immediately taps Export sees `pending_count: 0`. Hardcoding the override would make
  `PrepareExport` skip its check entirely and ship a zip missing those photos —
  reintroducing the exact silent drop FR-11 exists to prevent, and breaking success
  criterion 6.

  1. ``await api.downloadFile(`/jobs/${id}/images.zip`, new Directory(Paths.cache))`` — no
     override flag.
  2. **On a 409** (detected from the status code — the error body is unreachable, see
     Step 7), fetch the count with a **fresh, uncached** `GET
     /jobs/${id}/images/export-status` and read `pending_count` from it. Then
     `Alert.alert` — `"N photo(s) are still uploading. Export anyway?"` with Cancel /
     Export Anyway. Cancel aborts (FR-11). On confirm, retry the download once with
     `?acknowledge_pending=true` (FR-12: *proceed despite*, never *include*).

     Force a fresh `exportStatus.refetch()` and use the returned response, never the
     previously cached value — a stale value here would display the wrong number. If
     this refresh fails, still show the dialog with generic wording rather than
     blocking the export; the count is cosmetic and the 409 has already established
     that something is pending.
  3. `Sharing.shareAsync(file.uri, { mimeType: 'application/zip', UTI: 'public.zip-archive' })`
     using the `File` returned by `downloadFile`, then **delete the cached file in a
     `finally`**. The zip is named after the insured rather than the export, so
     `idempotent: true` only ever overwrites the *same job's* file — exporting several
     jobs would otherwise accumulate one cached zip per job, each potentially hundreds
     of MB, reclaimed only by iOS disk pressure. iOS copies the file during the share
     itself, so dropping it once `shareAsync` settles is safe. (The PDF flow deletes its
     stale file before downloading, `index.tsx:98`; this achieves the same thing without
     leaving one behind between exports.)
  4. Other errors → `logger.error` + `Alert.alert`, matching the PDF flow.
  5. `isExportingPhotos` state drives the button's `loading` prop, and must stay set
     across the confirm-and-retry path.

  The cached `export-status` count is used only for FR-2 button gating and the NFR-5
  warning line. It reports no pending count — the 409 is the single source of truth
  for that.

### Step 9 — Mobile: truthful room-delete dialog (FR-15)

**File:** `mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx` (~line 91)

The dialog currently reads `Remove "<room>" and all its items?`, where "items" means
line items — photos survive today. After Step 6 it destroys photos too. Update it to
name photos with a count, in the style of the job-delete dialog (`index.tsx:115-146`).
Include "This cannot be undone."

**Count every photo in `roomPhotos`, not just `status === 'ready'`.** The dialog's job
is to tell the user what they are about to lose, and they are about to lose everything
the grid is showing them — an `uploading` or `failed` tile disappears along with the
room just as surely as a ready one. Counting only ready entries would state a smaller
number than the number of tiles visible on screen, which reads as a bug to the user.

The server side supports this: `DeleteImagesByRoom` is not scoped by `upload_status`
(Step 2), so it removes PENDING rows too. The one imprecise case is a photo whose
presign never succeeded and therefore has no row at all — it is still counted, so the
dialog can overstate by one. For an irreversible destructive action, overstating is the
safe direction to err, and matching what the user can see matters more than matching
the row count they cannot.

### Step 10 — Invalidate export status after mutations

Photo upload, photo delete, and room delete all change `photo_count`. Invalidate
`['jobs', id, 'export-status']` wherever `['jobs', id, 'images']` is already
invalidated or written (`mobile/lib/hooks/useRoomPhotos.ts`), and after room deletion
in `useRoomView.ts`.

This keeps the FR-2 gate and NFR-5 warning reasonably fresh. It is explicitly **not**
sufficient to gate pending uploads — the count is invalidated on upload success, not
at presign when the PENDING row appears, which is why Step 8 treats the server's 409
as authoritative.

## Tests

Derived from the requirements, not from the code. Write each test with its step.

### Unit — `internal/service/image_export_test.go` (new)

Table-driven against `PrepareExport` with a fake store. No object store needed — this
is why the split exists.

1. Photos across three rooms produce three folders with the right names (FR-5).
2. A room with zero photos produces no folder and no entries (FR-5).
3. Two rooms named "Kitchen" produce `Kitchen` and `Kitchen (2)`, with each room's
   photos under its own folder and no photo lost or duplicated (FR-6).
3b. **Empty duplicate is dropped before disambiguation:** rooms
   `[Kitchen (0 photos), Kitchen (3 photos)]` produce exactly one folder named
   `Kitchen` — **not** `Kitchen (2)`. This is the rule-ordering regression test; tests
   2 and 3 each exercise one rule alone and would both pass with the ordering wrong.
3c. **Generated suffix collides with a real room name:** rooms `Kitchen`, `Kitchen`,
   `Kitchen (2)` (all with photos) produce three *distinct* folders, with no two
   buckets sharing a name and no photo merged across rooms (FR-6).
4. An image whose `room_id` matches no room lands under `Unassigned` (FR-8).
5. An image with `room_id = "job"` lands under `Unassigned` (assumption 8).
6. A real room named "Unassigned" **with photos**, plus orphaned images: the real room
   keeps `Unassigned` and the orphan bucket becomes `Unassigned (2)` — never the
   reverse. This pins the orphan bucket's last-place ordering.
7. Entry paths are `<Folder>/<Folder>-01.jpg` numbered in `created_at` order, and
   `image/png` yields `.png` (FR-7).
8. Numbering passes 09→10 correctly with 10+ photos in one room.
9. Sanitization: a room named `Kitchen/Bath` does not create a nested path; control
   characters are replaced; a room name that sanitizes to empty falls back to
   `Unnamed Room`;
   over-long names are truncated (FR-10).
9b. **Truncation boundary:** a name longer than 60 runes whose 60th character is a
   space, and one whose 60th is a `.`, both yield a folder with no trailing space or
   dot — proving trim runs after truncation. Windows Explorer rejects such components.
9c. **Multibyte truncation:** an over-long room name in a non-Latin script yields a
   folder name that is valid UTF-8 — proving rune-wise, not byte-wise, truncation.
10. Zip filename is `First Last-images.zip`; a job with no insured name gives
    `job-<8 hex>-images.zip` (FR-4, assumption 10).
10b. **Names with nothing alphanumeric** all yield `job-<8 hex>-images.zip`. Cover
    **both** distinct paths, which fail differently: `...` (sanitizes to empty, because
    dots are trimmed) and `///` (sanitizes to `___`, because slashes become underscores
    and underscores are not trimmed). A test using only `...` would pass against an
    implementation that merely checks for an empty sanitize result and would still ship
    `___-images.zip`.
10c. **A room** named `///` still yields folder `___`, confirming `sanitize` was not
    changed and the alphanumeric rule is scoped to the filename path.
11. A recent PENDING row returns `*PendingUploadsError` with the right count, and
    `errors.Is(err, ErrConflict)` holds (FR-11).
12. A PENDING row older than the 15-minute TTL neither blocks nor warns (FR-13).
13. `acknowledgePending = true` skips the check and plans only COMPLETE photos
    (FR-11, FR-12).
14. A job with zero photos returns `ErrValidation` (FR-2 backstop).
15. A job belonging to another tenant returns `ErrNotFound` (NFR-3).

### Unit — `WriteExportZip`

16. With a fake object store, the produced bytes parse via `zip.NewReader`, contain
    exactly the planned paths, and each entry's `Method` is `zip.Store` (NFR-2).
17. Every fetched body is closed, including on the error path — assert with a fake
    whose `ReadCloser` records `Close()` calls.
18. A mid-stream `Get` failure returns an error and produces bytes that **fail** to
    parse as a zip (no central directory) — the failure must be loud.
18b. **Handler aborts the connection**: with a fake object store failing on the second
    entry, the `ExportZip` handler panics with `http.ErrAbortHandler`. Assert the
    panic value identity — this is the mechanism that turns a corrupt archive into a
    failed download, and `return nil` would silently pass tests 16–18 while shipping a
    clean 200 to the client.

### Unit — room-delete cascade, in `internal/service/` job tests

Requires the `jobStore` interface extraction from Step 6b; these cannot be written
against the current concrete `*store.Queries`.

19. `RemoveRoom` deletes that room's image rows and calls object delete for each
    returned key (FR-14).
20. An object-delete failure is logged but the request still succeeds.
21. If `DeleteImagesByRoom` fails, the room is still removed (proving the ordering) and
    the request succeeds — degrading to the orphan case. **This is the regression test
    for the plan's central safety argument**: that ordering, not atomicity, is what
    makes the non-transactional cascade safe.

### Integration — `internal/integration/images_test.go` (extend)

Follows the existing testcontainers + MinIO setup.

22. End-to-end: create a job with two rooms, upload and confirm photos in each, `GET
    /jobs/:jobId/images.zip`, and assert the response's content type, the
    `Content-Disposition` filename, the folder/file structure, and that each entry's
    bytes match what was uploaded.
23. `GET /jobs/:jobId/images/export-status` reports the right `photo_count` (COMPLETE
    rows only) and `pending_count` (PENDING rows inside the 15-minute window only), and
    returns `404` for another tenant's job.
24. Deleting a room removes its photos from a subsequent export and from the object
    store.

### Mobile

No test framework exists in `mobile/` (project CLAUDE.md). Verify by screenshot and
Maestro per the repo conventions: the export control hidden on a photo-less job,
visible with photos, the ≥10 warning line, and the updated room-delete dialog.

## Edge cases

| Case | Handling |
|---|---|
| R2 fetch fails mid-stream | Status 200 is already committed and cannot be changed. Close the current body, log, abandon **without** calling `zw.Close()`, then `panic(http.ErrAbortHandler)` so the connection closes without its terminating chunk and the client's download rejects. Both halves are required: skipping `Close()` alone still yields a well-formed 200 that `downloadFileAsync` resolves. |
| Hundreds of object bodies | Close each explicitly per iteration via a helper function. `defer` inside the loop would pin every connection open until the function returned. |
| Room name with `/` | Sanitized to `_`, so it cannot create nested zip paths or escape the folder. |
| Room name sanitizing to empty | Falls back to `Unnamed Room`, then through normal duplicate disambiguation. |
| Duplicate room names | ` (2)`, ` (3)` in JSONB array order (FR-6). |
| Real room named "Unassigned" | Keeps the plain name; the orphan bucket is disambiguated to `Unassigned (2)`. |
| Job with no insured name | `job-<first 8 of uuid>-images.zip` (assumption 10). |
| Pending upload with no server row | Undetectable by design (requirements, FR-11 note). Not handled. |
| `downloadFileAsync` on a non-2xx response | **Verified**: it rejects with `UnableToDownload` including the status code, and creates no file (`ExpoFileSystem.types.d.ts:260-263`). This is what lets Step 8 branch on the 409. No client-side file validation is needed for error statuses. |
| Room deleted between planning and streaming | The plan is built from one `ListImagesByJob` snapshot. A key deleted in between surfaces as `ErrObjectNotFound` mid-stream and is handled as an abort, above. |
| Partial file left on Android after an abort | `downloadFileAsync` streams straight into the target file on Android, so an aborted transfer may leave a partial file; iOS downloads to a temp location and moves on success only (`ExpoFileSystem.types.d.ts:250-254`). The promise rejects on both, so the error path must not share the file — and `idempotent: true` means the next attempt overwrites any remnant. |
| Leftover cache file from a previous export | `idempotent: true` on the download, or it rejects with `DestinationAlreadyExists`. |
| PENDING rows deleted with a room | Their R2 objects become unreachable garbage — accepted, see Step 2. |

## Verification

```bash
# Backend
go build ./...
go vet ./...
go test ./...
go test -tags=integration -v -count=1 -timeout=120s ./internal/integration/...

# Mobile
cd mobile && npx expo lint
```

Also required:

- `sqlc generate` after Step 2; confirm `internal/store/images.sql.go` regenerated and
  nothing else drifted.
- Screenshot verification of the job detail Export section and the room-delete dialog,
  per repo conventions (explicit simulator UDID from `mobile/.env.development`).
- **Confirm the shared file's name** (FR-4): run a real export from the simulator and
  check the name in the share sheet is `<First Last>-images.zip`, not a
  client-generated cache name. This is the one requirement that can pass every unit
  test and still be wrong end to end.
- **Success criterion 8 (memory):** export a job with 100+ photos while watching the
  API process's RSS, and confirm it stays flat rather than tracking total export size.
  No automated test covers this — NFR-1 is a property of streaming that only shows up
  under real load.
- **Railway proxy limits — now verified, no longer an open risk.**
  [Railway's specs](https://docs.railway.com/networking/public-networking/specs-and-limits)
  state HTTP requests "can run for up to **15 minutes** if data keeps transferring …
  and are otherwise closed after **5 minutes with no data transferred**."

  - The **5-minute idle timeout is a non-issue**: the export continuously copies object
    bodies, so it is never idle.
  - The **15-minute absolute cap applies even while data is transferring**. There is no
    keep-alive that extends it, and a dynamically-generated streamed zip supports no
    range requests, so there is no resume. Past 15 minutes the export fails.
  - The binding constraint is the *client's* download speed, not the server. Rough
    ceilings: ~110 MB at 1 Mbps, ~220 MB at 2 Mbps, ~560 MB at 5 Mbps, ~1.1 GB at
    10 Mbps. A typical 30–60 photo job (~100–200 MB) is comfortably inside the cap.
  - **Failure is safe**: a proxy cut is indistinguishable from the deliberate
    `http.ErrAbortHandler` abort, so the download rejects and nothing corrupt is
    shared.
  - **Escape hatch if it ever bites:** the rejected persist pattern serves the zip from
    R2 via a presigned URL, which never traverses Railway's proxy and is therefore
    uncapped. Railway also invites requests for higher limits at team@railway.com.

  Still worth a real-world check during 8a: export a large job from the deployed
  environment on a realistic connection and confirm it completes.

## Explicit assumptions

1. `sqlc` is available locally; generated files are committed.
2. Interface changes require updating the existing fakes in
   `internal/service/image_confirm_test.go`: one `Get` stub on `confirmRaceObjects`
   (line 60) for `ImageObjectStore`, **and** `CountRecentPendingImagesByJob` +
   `CountCompleteImagesByJob` stubs on `confirmRaceQueries` (lines 17-56) for
   `imageStore`.
3. `ListImagesByJob` already returns only COMPLETE rows ordered by `created_at`, so no
   re-sorting is needed.
4. `PresignGetObject` is local signing with no network call — irrelevant to the export
   path, which uses `Get`, but it is why reusing the images list for a count was
   considered at all.
5. Echo's router handles `:id` and `:jobId` at the same position (both already exist
   in `main.go` and work in production), so the new routes add no routing risk.
6. The mobile app runs on a dev client, not Expo Go — but no native dependency is
   added either way (NFR-4).

## Deferred / out of scope

- Upload quotas and rate limiting — [REC-25](https://linear.app/reclaimconstruction/issue/REC-25/limit-image-uploads-to-bound-r2-storage-cost).
- Resumable or chunked downloads; a real progress bar (NFR-5).
- Any export-side size or count cap (NFR-6).
- A background sweeper for already-orphaned photos.
- Deleting R2 objects when a whole *job* is deleted — pre-existing gap, unchanged.

## Revision history

Revised after stage 7 (`plan-critic`). Eight findings, all verified against the source
before being applied. Two were genuine design errors, not omissions:

- **Mobile hardcoded `acknowledge_pending=true`**, which made FR-11's server check dead
  code and left a stale cached count as the only pending gate. Step 8 now treats the
  server's 409 as authoritative.
- **`return nil` on a mid-stream failure** produced a well-formed 200, so the client
  resolved and shared a corrupt archive. Step 5.6 now panics with
  `http.ErrAbortHandler`.

Also corrected: the shared file was to be named from a client-chosen cache filename,
discarding FR-4 entirely (Step 7); folder-naming rule ordering was undefined (Step 3);
`internal/integration/api_test.go` is a second route registry and wiring site the plan
had missed (Steps 5, 6); `JobService` needed a store-interface extraction for tests
19–21 to be writable at all (Step 6b); and `sanitize` had trim-order and byte-slicing
bugs (Step 3).

One assumption was corrected in our favor: `downloadFileAsync` **does** reject on
non-2xx with the status code and creates no file. The plan had flagged this as
unverified and worked around it; the workaround is what caused the FR-11 error above.

**Revised again during stage 8a**, after Codex correctly refused to implement a
contradiction. The stage-7 fix said mobile should "read `pending_count` from the 409
body" — but `File.downloadFileAsync` discards the response body *and* headers on a
non-2xx, surfacing only the status code (verified in both native implementations). The
409 gate itself is unaffected, since the status code is what gates. Only the dialog's
count was unreachable.

Resolution: keep the native download, and on a 409 fetch the count with one fresh
uncached call to `export-status`, which regains `pending_count` for that purpose only.
Rejected: hand-rolling the download with `expo/fetch` streaming into a `FileHandle` —
technically viable and it would expose the body, but it pushes every byte of a
multi-hundred-MB zip across the JS bridge instead of streaming natively, which is the
cost the whole streaming design exists to avoid.

Note `export-status` briefly returned `photo_count` alone (it was trimmed when the 409
appeared to carry its own count). `pending_count` is back, but strictly as dialog
wording — never as the gate.

Also verified and closed out: Railway's proxy limits (see Verification) — previously
the one open risk to the streaming design.

## Upstream impact

No requirement changed. Two things this stage settled that the requirements left open,
both consistent with them:

- The precondition data moved to a dedicated `export-status` endpoint rather than
  reusing `GET /jobs/:id/images`. FR-2 only required that the count be available.
- FR-14's cascade is explicitly non-transactional, with ordering as the safety
  mechanism. The requirements listed transactionality as an open question for this
  stage; it is now answered.
