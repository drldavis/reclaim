# Room Photos — Implementation Plan

## Context

Workers need to quickly take/upload photos of rooms on a job; managers review them per room. Designed collaboratively in a feature-design session — every choice below is a settled decision, not a suggestion. Implementation is intended for a Sonnet subagent with no session context; this document must be followed precisely. If a step turns out to be wrong or impossible, stop and report rather than improvising.

**Step 0:** Copy this plan verbatim to `docs/tasks/room-images-plan.md` as the durable record.

## Settled decisions

- New `images` table anchored to `job_id` (FK, cascade). `room_id` is `TEXT` holding the client-generated room id from `jobs.rooms` JSONB, or the sentinel `"job"` for job-level images — same sentinel convention as `line_items.item_data`. Not polymorphic, no JSONB.
- Upload goes **through the API** as multipart POST (no presigned PUT). Server stores to R2 via the existing `internal/objectstore` client.
- Serving via presigned GET URLs (TTL 1 hour), same pattern as `internal/service/pdf.go:122`.
- Object keys: `images/<tenantID>/<jobID>/<imageID>.<ext>` (tenant-prefixed like `pdfs/...`, see `pdf.go:129-131`).
- Client compresses with `expo-image-picker` `quality: 0.7` (forces JPEG re-encode, solves HEIC), **no dimension resize**.
- Server backstop: 15MB body limit on the upload route; content-type allowlist `image/jpeg`, `image/png`.
- Orphaned R2 objects on room/job deletion are **accepted** (rows cascade with job; room deletion leaves invisible rows). Explicit image DELETE does best-effort R2 object delete.
- No per-room photo count limit. No offline upload queue. No photos in the PDF. No job-level photos UI (backend supports it via the sentinel; UI deferred).
- New mobile deps (approved): `expo-image-picker`, `expo-image`, `react-native-image-viewing`.
- New feature components (approved): `components/PhotoGrid.tsx`, `components/PhotoViewer.tsx`.

## Backend

### 1. Migration `db/migrations/000006_add_images.{up,down}.sql`

```sql
CREATE TABLE images (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id    UUID NOT NULL REFERENCES tenants(id),
  job_id       UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
  room_id      TEXT NOT NULL,
  object_key   TEXT NOT NULL,
  content_type TEXT NOT NULL,
  created_by   UUID NOT NULL REFERENCES users(id),
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX ON images(job_id);
CREATE INDEX ON images(tenant_id);
```

Down: `DROP TABLE images;`

### 2. Queries `db/queries/images.sql` + `sqlc generate`

Follow the style of `db/queries/line_items.sql`. Since `images` has its own `tenant_id`, filter on it directly (no join needed):

- `InsertImage :one` — insert (tenant_id, job_id, room_id, object_key, content_type, created_by) RETURNING *
- `ListImagesByJob :many` — WHERE job_id = $1 AND tenant_id = $2 ORDER BY created_at ASC
- `GetImage :one` — WHERE id = $1 AND tenant_id = $2
- `DeleteImage :exec` — WHERE id = $1 AND tenant_id = $2

### 3. `internal/objectstore/r2.go` — add `Delete`

`Delete(ctx, key)` via `s3.DeleteObject`, mirroring the error-wrapping style of `Upload`/`PresignGet`.

### 4. `internal/service/image.go` — ImageService

Mirror `pdf.go`'s structure: define a small consumer-side interface for the object store (Upload / PresignGet / Delete) implemented by `objectstore.Client`. Use typed errors from `service/errors.go`.

- `Upload(ctx, tenantID, userID, jobID, roomID, contentType string, data []byte)`:
  - `ErrValidation` if contentType not in {image/jpeg, image/png} or roomID empty. Do **not** validate roomID against the job's rooms JSONB (rooms are client-defined; `"job"` sentinel must pass).
  - Verify job ownership via the existing tenant-scoped GetJob query (`ErrNotFound` if missing).
  - Generate image UUID; ext `.jpg`/`.png` from content type; key `images/<tenantID>/<jobID>/<imageID><ext>`.
  - R2 upload first, then `InsertImage`. If the insert fails, best-effort delete the just-uploaded object.
- `List(ctx, tenantID, jobID)`: verify job, list rows, presign each URL (TTL 1h — presigning is local computation, per-row is fine). Returns id, roomId, url, contentType, createdAt.
- `Delete(ctx, tenantID, imageID)`: `GetImage` (tenant-scoped, `ErrNotFound`), delete row, then best-effort `objects.Delete` — log failure, don't fail the request.

### 5. `internal/handler/image.go`

Follow `handler/line_item.go` conventions exactly (constructor, `mapServiceError`, tenantID/userID extraction from Echo context as done in existing handlers). Upload reads `c.FormFile("file")` and `c.FormValue("room_id")`; take content type from the multipart file header. JSON response field naming must match the convention in `handler/job.go`.

### 6. Routes in `cmd/api/main.go`

The `r2Client` is currently constructed at `main.go:165` just before the PDF handler — construct the image handler after it (or hoist the client construction; either is fine):

```go
imageHandler := handler.NewImageHandler(service.NewImageService(queries, r2Client))
api.POST("/jobs/:id/images", imageHandler.Upload, echomiddleware.BodyLimit("15M"))
api.GET("/jobs/:id/images", imageHandler.List)
api.DELETE("/images/:id", imageHandler.Delete)
```

Route shape intentionally mirrors line-items (nested under jobs for collection ops, flat for item ops).

### 7. Integration test

Extend `internal/integration/` following the existing patterns there (MinIO is already wired for the objectstore — see the package comment in `r2.go`). Cover: upload → list returns record with fetchable URL → delete → list empty; upload to another tenant's job returns 404; bad content type returns 400.

## Mobile

### 8. Dependencies + config

- `npx expo install expo-image-picker expo-image`; `npm install react-native-image-viewing`
- `app.json`: add the `expo-image-picker` plugin with camera and photo-library permission strings.
- **Native modules added → the dev client must be rebuilt (`npm run ios`) before anything can be tested in the simulator.**

### 9. `lib/api.ts` — multipart support

Add `postForm<T>(path: string, form: FormData)` to `useApiClient`. Critical: it must **not** set `Content-Type` (fetch sets the multipart boundary). `apiFetch` (`api.ts:55-67`) currently hardcodes `Content-Type: application/json` — restructure so the JSON default only applies to non-FormData bodies. Same 401/AuthError/ApiError handling as `post`.

### 10. `lib/hooks/useRoomImages.ts`

- `ImageRecord`: `{ id, roomId, url, contentType, createdAt }`.
- Query key `['jobs', jobId, 'images']` (matches existing key convention). Fetch **all** job images via `GET /jobs/:id/images`; filter by `roomId` inside the hook — same approach as `useRoomView` filtering job-wide line items.
- `uploadImage` mutation: build `FormData` with `file: { uri, name, type }` (RN FormData file shape) and `room_id`; `postForm`; invalidate `['jobs', jobId, 'images']`.
- `deleteImage` mutation: `del('/images/' + id)`; invalidate same key.
- Local pending-upload state: array of `{ localId, uri, status: 'uploading' | 'failed' }` exposed to the grid, with a `retry(localId)` function. Multiple parallel uploads (multi-select) are independent entries.

### 11. `components/PhotoGrid.tsx` (new)

Props: `{ images, pending, onAdd, onPressImage, onRetry }`. 3-column grid; first tile is an "add" tile with a camera icon (Ionicons, consistent with existing icon usage). Image tiles use `expo-image`'s `Image` with `source={{ uri: img.url, cacheKey: img.id }}` — the cacheKey is load-bearing: presigned URLs rotate every fetch and would otherwise bust the cache and re-download over cell data. Pending tiles render the local uri with a spinner overlay; failed tiles show a retry affordance calling `onRetry`. Style with NativeWind classes + `cn()` per the design system; no amber (the FAB owns the screen's single accent).

### 12. `components/PhotoViewer.tsx` (new)

Wraps `react-native-image-viewing`'s `ImageViewing` (gives pinch-zoom + swipe paging). Props: `{ images, initialIndex, visible, onClose, onDelete }`. Use its `HeaderComponent` for a close button and a delete (trash) button; delete confirms via `Alert.alert` then calls `onDelete(imageId)`. Known accepted limitation: the library uses core `Image` internally, so full-size views may re-download despite the thumbnail cache.

### 13. Room screen `mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx`

- Add a **Photos** section below Line Items, inside the existing ScrollView: section label "PHOTOS" styled identically to the "LINE ITEMS" label (`[roomId].tsx:118-120`), then `PhotoGrid`. When there are no photos the section still renders with just the add tile.
- Add-tile press → `Alert.alert` action sheet: "Take Photo" (`launchCameraAsync`) / "Choose from Library" (`launchImageLibraryAsync` with `allowsMultipleSelection: true`) / "Cancel".
- `headerRight`: add a camera icon `Pressable` next to the existing trash icon, same style (`paddingHorizontal: 8` — required pattern for header buttons, see `[roomId].tsx:93-103`), launching the camera directly (quick-capture user story).
- Picker options: `quality: 0.7`, images only. Permission denied → `Alert` telling the user to enable it in Settings.
- Each returned asset → `uploadImage` with the asset's `mimeType` (fallback `image/jpeg`).
- Tap thumbnail → `PhotoViewer` at that index.

## Out of scope (do not build)

Offline upload queue; job-level photos UI; photos in the generated PDF; captions/notes; per-room count limits; R2 orphan cleanup; presigned PUT upload path.

## Verification

Backend: `go vet ./...`, `go test ./...`, then integration: `go test -tags=integration -v -count=1 -timeout=120s ./internal/integration/...` (needs Docker; `make docker-up`).

Mobile: `npx expo lint`; rebuild dev client (`npm run ios`); sign in with the dev credentials from the repo CLAUDE.md. **The iOS simulator has no camera** — end-to-end verify via "Choose from Library" (the simulator has sample photos); the camera path can only be smoke-tested for the permission alert. Verify: photo uploads and appears in the grid; grid persists across app reload (cache + refetch); full-screen viewer opens with pinch-zoom and swipe; delete removes the photo. Finish with `npm run screenshot room-detail` (needs `make docker-up`) and read the screenshot to confirm the Photos section renders correctly against the design language in `mobile/designs/room-detail.png`.
