# Export Images to ZIP — Implementation Plan Explained

The plan adds a server-streamed, per-job photo ZIP that the mobile app downloads
and hands to the iOS share sheet. It also fixes the related problem where deleting
a room currently leaves its photos behind.

This is an implementation plan, not implemented code yet. The current code has no
ZIP routes, export service, export button, or room-photo cascade.

## End-to-end flow

```text
Job detail screen
  → GET export-status
  → show Export Photos when complete photos exist
  → authenticated GET images.zip
  → on 409, fetch the pending count and ask whether to continue
  → API prepares folder/file names
  → API streams R2 objects through a ZIP writer
  → mobile opens the iOS share sheet
```

### 1. Mobile checks whether exporting makes sense

A new `useJobExportStatus` query will call:

```text
GET /api/v1/jobs/:jobId/images/export-status
```

It returns:

```json
{
  "photo_count": 12,
  "pending_count": 2
}
```

This lets the existing Export section:

- Hide “Export Photos” when there are no complete photos.
- Warn that exports of 10 or more photos may take a few minutes.
- Warn before proceeding when recent uploads are still pending.

This is intentionally separate from the ZIP endpoint. The status endpoint returns
structured JSON for UI decisions; the ZIP endpoint remains a pure byte stream. That
decision is documented near the beginning of the
[implementation plan](implementation-plan.md#architecture-decisions-settled-in-this-stage).

“Recent pending” means younger than the existing 15-minute upload URL lifetime
defined in [`image.go`](../../../internal/service/image.go). Older pending rows are
considered abandoned and do not block exporting.

### 2. Mobile asks before omitting uploads in flight

If the ZIP request returns `409`, the app refreshes `pending_count` and asks
whether to export anyway. The ZIP request is the authoritative check because a
status response can become stale before the export starts.

If the user continues, it requests:

```text
GET /api/v1/jobs/:jobId/images.zip?acknowledge_pending=true
```

The name matters: `acknowledge_pending` means “I know incomplete uploads will be
omitted.” It does not mean the ZIP should include pending photos. Only `COMPLETE`
rows are ever exported.

The database already provides the correct complete-photo source:
`ListImagesByJob` filters on `upload_status = 'COMPLETE'` and sorts by `created_at`,
as shown in [`images.sql`](../../../db/queries/images.sql).

### 3. The ZIP request is downloaded with authentication

The PDF flow currently receives a presigned public URL and downloads it directly in
[`index.tsx`](../../../mobile/app/(app)/jobs/[id]/index.tsx). The ZIP endpoint is
different: it is an authenticated API route.

Therefore, the plan adds `api.downloadFile(path, directory)` to
[`api.ts`](../../../mobile/lib/api.ts). That helper obtains the current Clerk JWT
and sends it as an `Authorization` header while `expo-file-system` writes the
response directly into a cache file.

Once complete, the app calls `Sharing.shareAsync` with the ZIP MIME type and iOS UTI.

## Backend preparation versus streaming

The most important architectural choice is splitting the work into two methods:

- `PrepareExport`: validates the request and calculates exactly what the archive
  should contain.
- `WriteExportZip`: performs only R2 reads and ZIP writes.

These will live in a new `image_export.go` file but remain methods on the existing
`ImageService`. That service already separates database access and object storage
behind interfaces in [`image.go`](../../../internal/service/image.go).

### `PrepareExport`

Before sending any response bytes, it will:

1. Parse the tenant and job IDs.
2. Verify that the job belongs to the authenticated tenant.
3. Reject recent pending uploads unless acknowledged.
4. Load complete photos in capture order.
5. Reject jobs with zero photos.
6. Read the job’s room array.
7. Produce an `ExportPlan`.

The plan is essentially:

```go
type ExportPlan struct {
    Filename string
    Entries  []ExportEntry
}

type ExportEntry struct {
    ObjectKey string // Where the bytes live in R2
    ZipPath   string // Where the photo appears inside the ZIP
}
```

For example:

```text
R2 object:
images/<tenant>/<job>/<image>.jpg

ZIP path:
Kitchen (2)/Kitchen (2)-03.jpg
```

This split makes all the complicated naming behavior unit-testable without
downloading objects or constructing an HTTP response.

## Folder and file naming

The naming logic is intentionally order-sensitive.

### 1. Group by room identity

Photos are grouped by `room_id`, not room name. This prevents two distinct rooms
both named “Kitchen” from being merged.

Rooms are processed in their JSON array order. Photos whose `room_id` no longer
matches a room go into an orphan bucket called `Unassigned`. The existing data model
permits this because images store a room ID string while rooms themselves live
inside the job’s JSONB array.

The `"job"` sentinel also becomes unassigned because it does not correspond to a
real room.

### 2. Remove empty rooms

Rooms with no photos are discarded before assigning duplicate suffixes.

That ordering avoids this confusing result:

```text
Rooms:
1. Kitchen — no photos
2. Kitchen — 3 photos

Wrong:
Kitchen (2)/...

Correct:
Kitchen/...
```

The first room should not consume the plain `Kitchen` name if it will not appear in
the archive.

### 3. Sanitize and disambiguate

Names are made safe for ZIP paths by:

1. Replacing path separators, Windows-invalid characters, and control characters
   with `_`.
2. Truncating to 60 Unicode runes.
3. Trimming surrounding whitespace and periods.
4. Falling back to `Unnamed Room` if nothing remains.

Truncation uses runes rather than bytes so a multibyte character is not split into
invalid UTF-8.

Duplicate sanitized names then receive stable suffixes:

```text
Kitchen
Kitchen (2)
Kitchen (3)
```

The `Unassigned` bucket is always last. Therefore, if an actual room is named
“Unassigned,” the result is:

```text
Unassigned/...
Unassigned (2)/...   ← orphaned photos
```

### Photo names

Photos retain their existing `created_at` order and become:

```text
Kitchen/Kitchen-01.jpg
Kitchen/Kitchen-02.png
Kitchen/Kitchen-03.jpg
```

The extension primarily comes from the stored content type. The current mapping
already defines JPEG and PNG extensions in
[`image.go`](../../../internal/service/image.go).

The downloaded archive is named after the insured:

```text
John Smith-images.zip
```

If the job has no usable insured name:

```text
job-<first-eight-UUID-characters>-images.zip
```

## Streaming the ZIP

`WriteExportZip` will open each R2 object and copy it directly into the HTTP response
through a ZIP writer:

```text
R2 response body → ZIP entry → HTTP response → mobile cache file
```

It never loads the whole image or archive into memory, so memory remains roughly
constant even for hundreds of photos.

The object-store client currently supports metadata checks with `Head` in
[`r2.go`](../../../internal/objectstore/r2.go). Step 1 adds the corresponding `Get`
method, returning an `io.ReadCloser`.

Two details are especially important:

- ZIP entries use `zip.Store`, not Deflate. JPEGs and PNGs are already compressed.
- Each R2 body must be closed before moving to the next photo. A `defer` directly
  inside the outer loop would retain every connection until the entire export
  finished.

## Why mid-stream errors are handled unusually

Before streaming starts, failures can still produce normal `404`, `409`, or
validation responses.

After the API has sent `200 OK` and some ZIP bytes, it cannot replace that response
with JSON. If an R2 object then fails:

1. The current object body is closed.
2. The ZIP writer is deliberately not closed.
3. The handler panics with `http.ErrAbortHandler`.
4. `net/http` closes the connection without completing the chunked response.

Not closing the ZIP omits its central directory, making the partial archive
unmistakably corrupt. Aborting the HTTP response should make the mobile download
reject.

This is preferable to closing the ZIP normally, which would produce a valid-looking
archive silently missing one or more claim photos. The rationale is explained in the
[handler section of the plan](implementation-plan.md#step-5--handlers-and-routes).

## Room deletion cascade

Today, `RemoveRoom` only removes the room from the job’s JSONB array, as seen in
[`job.go`](../../../internal/service/job.go). Its image rows and R2 objects survive.

The proposed order is:

1. Remove the room from the job.
2. Delete every image row for that room, including pending rows.
3. Best-effort delete each corresponding R2 object.
4. Return the updated job.

This intentionally has no transaction.

If photo cleanup fails after the room is removed, the remaining images become
orphans and are safely exported under `Unassigned`. The reverse order is more
dangerous: photos might be destroyed and then room deletion might fail, leaving a
visible room whose evidence disappeared.

Object deletion is best-effort, matching the existing individual image deletion
behavior in [`image.go`](../../../internal/service/image.go).

Deleting pending rows has a known tradeoff: an in-progress upload might still reach
R2 afterward and become unreachable garbage. The plan accepts that over allowing a
deleted room’s photo to later reappear.

Because deletion now destroys photos, the current dialog in
[`[roomId].tsx`](../../../mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx) must state
the number of photos and say the operation cannot be undone.

## Important gotchas

- Every database operation is tenant-scoped, and the status endpoint must explicitly
  verify that the job exists. Otherwise, another tenant’s job ID could misleadingly
  return `{0,0}`.
- Both production routing and the integration test’s separate route registry must be
  updated. Missing the latter can pass normal Go tests but fail integration tests.
- Export-status cache data must be invalidated after upload, photo deletion, and room
  deletion.
- `Content-Disposition` must include both quoted `filename` and UTF-8 `filename*`;
  this determines the actual filename shared by iOS.
- Behavior of `File.downloadFileAsync` for non-2xx responses still needs
  verification. It may conceivably save an error response as a file.
- Railway’s timeout behavior for very large streamed responses remains the principal
  deployment risk.

Overall, the plan is optimized around one safety principle: it is better to surface
an unmistakable export failure or include an orphan under `Unassigned` than to
silently omit claim evidence.
