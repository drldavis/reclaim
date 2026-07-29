# Requirements — Export Images to Zip

- **Ticket**: [REC-10](https://linear.app/reclaimconstruction/issue/REC-10/export-images-to-zip)
- **Slug**: `export-images-zip`
- **Stage**: 1 of the plan-build pipeline

## Feature

Export all of a job's photos as a single zip, organized into one folder per room, so
a contractor can send documented damage to an insurance carrier.

## Goal / non-goals

**Goal.** A contractor on the job detail screen taps one control and gets a
`<job-name>-images.zip` through the iOS share sheet, containing every photo they have
taken for that job, grouped by room.

**Non-goals.**

- Delivering the zip anywhere itself (no email, no carrier upload, no cloud share).
  The share sheet hands off to whatever the user chooses.
- Selecting a subset of photos, rooms, or a date range. It is all-or-nothing per job.
- Including the PDF submission packet, line items, or any job metadata in the zip.
  Photos only.
- Any change to how photos are captured, uploaded, or displayed.

## Requirements

### Functional

**FR-1 — Export control.** The job detail screen's existing Export section gains an
export-images control alongside the PDF buttons.

**FR-2 — Control is gated on having photos.** The control is hidden or disabled when
the job has zero exportable photos. Job detail must fetch the job's image count to
determine this; it does not fetch the images query today.

**FR-3 — Endpoint.** A new authenticated endpoint streams the zip for one job,
shaped like `GET /api/v1/jobs/:id/images.zip`. It responds with `application/zip` and
a `Content-Disposition` filename. Nothing is persisted — no stored zip, no new
columns, no migration.

**FR-4 — Zip filename.** `<First Last>-images.zip`, built from the job's
`insured_first_name` and `insured_last_name` joined by a space, then sanitized per
FR-10.

**FR-5 — One folder per room.** Every room that has at least one exportable photo
gets a folder named after the room, sanitized per FR-10. A room with no photos gets
no folder — an empty directory tells a carrier nothing, and several unzip tools
discard empty entries anyway.

**FR-6 — Duplicate room names.** Room names are not unique: rooms are appended with a
raw `rooms = rooms || $3::jsonb` (`db/queries/jobs.sql:56`) and the client only
validates non-empty. Two rooms named "Kitchen" are distinct rooms with distinct
photos and must not be merged. The second and later duplicates get a numeric suffix
in room order: `Kitchen`, `Kitchen (2)`, `Kitchen (3)`.

**FR-7 — Photo filenames.** Within a folder, photos are named
`<FolderName>-NN.<ext>`, numbered sequentially from `01` in `created_at` order (the
order shown in the app). The prefix is the *disambiguated* folder name from FR-6, so
`Kitchen (2)` yields `Kitchen (2)-01.jpg`. The extension comes from the stored
`content_type` (`image/jpeg` → `.jpg`, `image/png` → `.png`). Room-prefixing is
deliberate: carriers routinely extract archives flat or drag files into an email, and
bare `01.jpg` collides the moment they do.

**FR-8 — Orphaned photos.** A photo whose `room_id` does not resolve to any room in
the job's `rooms` JSONB goes into a catch-all `Unassigned` folder rather than being
dropped. This covers photos orphaned before this ticket ships, a room deleted
concurrently with an export, and any future bug. Photos are evidence for an insurance
claim — silently omitting them is the worst available outcome.

**FR-9 — Which photos are exported.** Only `upload_status = 'COMPLETE'` rows, which
is what `ListImagesByJob` already returns.

**FR-10 — Path sanitization.** Room names and the insured name are free text and may
contain characters illegal in a zip path. Replace path separators (`/`, `\`), `:`,
and control characters; trim leading and trailing whitespace and dots. If a name
sanitizes down to nothing, fall back to a stable placeholder so the entry is still
addressable.

### In-flight uploads

**FR-11 — Warn, do not silently drop.** If the job has any `PENDING` image rows
younger than the 15-minute upload presign TTL (`internal/service/image.go:20`), the
endpoint rejects the request with `409` and reports how many. Mobile alerts
`"N photo(s) are still uploading. Export anyway?"` and, on confirm, re-requests with
an override flag and exports the complete photos.

**FR-12 — The override flag means "proceed", not "include".** It must be named so it
cannot be misread as including incomplete uploads — e.g. `acknowledge_pending`, never
`include_pending`. Incomplete photos are never in the zip under any flag.

**FR-13 — Abandoned uploads are ignored.** `PENDING` rows at or past the 15-minute
presign TTL neither block nor warn. They can no longer be confirmed through their
original URL, they are invisible everywhere in the app (`ListImagesByJob` filters
them and session state is gone), and the hourly reconciler will resolve them. Warning
about photos the user has never seen and cannot act on would wedge the export for up
to 24 hours.

### Room deletion cascade

**FR-14 — Deleting a room deletes its photos.** `RemoveRoom`
(`internal/service/job.go:211`) currently only rewrites the `rooms` JSONB, leaving
images behind with a `room_id` that resolves to nothing. It must also delete that
room's image rows and their R2 objects, following the established pattern in
`ImageService.Delete`: delete the rows, then best-effort delete the objects, logging
failures rather than failing the request.

**FR-15 — The confirmation dialog must tell the truth.** The room delete dialog says
`Remove "<room>" and all its items?` (`mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx:91`),
where "items" means line items. Once deletion destroys photos, that wording is
actively misleading. It must name photos and state the count, matching the stakes
already shown in the job delete dialog.

### Non-functional

**NFR-1 — Constant memory.** Each R2 object is streamed through the zip writer to the
response. Server memory must not scale with photo count or total export size. Photos
are capped at 15 MiB each with no cap on count, so a well-documented job can be
several hundred megabytes.

**NFR-2 — No compression.** The zip uses *Store*, not Deflate. JPEG and PNG are
already compressed; deflating them burns CPU on every export for a negligible size
difference.

**NFR-3 — Tenant scoping.** Every query is scoped by `tenant_id`, consistent with the
rest of the data layer. The endpoint requires a valid Clerk JWT like everything under
`/api/v1`.

**NFR-4 — No new native dependency.** The mobile side reuses `expo-file-system` and
`expo-sharing`, already in use for the PDF share flow.

**NFR-5 — Expectation-setting on long exports.** The control shows a loading state
while downloading and, at or above 10 photos, states that the export covers N photos
and may take a few minutes. The count is already fetched for FR-2, so this is
near-free. A true progress bar is explicitly rejected: the current
`File.downloadFileAsync` API exposes no progress callback, and wiring one would mean
the deprecated legacy `createDownloadResumable` path.

**NFR-6 — No size or count cap on the export.** An arbitrary cap would block a
legitimately well-documented job from reaching a carrier, and it would not address the
cost risk it appears to: an export cap bounds one download, while mass-upload abuse
costs R2 *storage*, which is recurring and accrues whether or not anything is ever
exported (R2 egress is free, so the read path is not the exposure). Bounding uploads
is [REC-25](https://linear.app/reclaimconstruction/issue/REC-25/limit-image-uploads-to-bound-r2-storage-cost),
which covers this concern at its source. Revisit an export-side limit only if real
usage shows a problem.

## Success criteria

1. A job with photos across three rooms exports a zip containing exactly three
   folders, each holding that room's photos in capture order, correctly named.
2. Two rooms named "Kitchen" produce `Kitchen` and `Kitchen (2)`, with no photo lost
   or duplicated between them.
3. A room with no photos produces no folder.
4. A photo whose room was deleted before this ticket shipped appears under
   `Unassigned`.
5. Deleting a room removes its photos from the app and from R2, and the confirmation
   dialog states the photo count beforehand.
6. Exporting with an upload in flight prompts to export anyway; confirming produces a
   zip of the complete photos only.
7. A job with zero photos offers no working export control.
8. Exporting a job of 100+ photos does not grow server memory proportionally.

## Explicit assumptions

Confirmed during this stage:

1. Export is per-job, launched from the job detail screen's existing Export section.
2. Only `COMPLETE` photos are exported — with the FR-11 warning so this is never
   silent for uploads the user can actually see.
3. The zip is a delivery artifact handed to the iOS share sheet, same as the PDF.
4. "Job name" means insured first + last name, matching the `(No name)` convention
   used throughout the UI.
5. This is a low-volume, single-contractor-per-tenant app; exports are occasional,
   not a hot path. This is what justifies the API proxying image bytes.
6. Zipping happens server-side in Go rather than on the client, so folder naming,
   orphan handling, and the pending-upload rules live once, next to the rooms data,
   and no native zip dependency or rebuild is needed on mobile.
7. The zip is streamed live rather than generated and stored like the PDF. A stored
   zip goes stale the moment a photo is added, and sending a carrier an export
   missing the last three photos is a worse failure than a long request.
8. Job-level photos (`room_id = "job"`) are not designed for. Photo capture exists
   only on the room screen (`mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx:250`), so
   they cannot be created today. No special case is written: `"job"` is not in the
   rooms JSONB, so it is already an unresolvable `room_id` and falls into the FR-8
   `Unassigned` folder for free.
9. Photos are ordered by `created_at`, matching the app.
10. A job with no insured name exports as `job-<first-8-of-job-uuid>-images.zip`.
    Such a job is an incomplete draft unlikely to reach a carrier, so an unambiguous
    traceable name beats a pretty one. *(Confirmed.)*
11. The NFR-5 warning threshold is **10 photos** — at or above that count, the UI
    states how many photos the export covers and that it may take a few minutes.
    *(Confirmed.)*

Rejected during this stage, recorded so they are not silently revisited:

- Client-side zipping — would need a native module plus a rebuild, and would
  duplicate naming and orphan logic into the client.
- The PDF generate-store-presign pattern — brings a migration, double bandwidth,
  storage cleanup, and stale-zip risk.
- Deleting existing orphaned photos via a background sweeper — a silent, unbounded
  destructive job keyed on JSONB membership has a blast radius of every photo on a
  job. The catch-all folder achieves the export's goal with no destructive risk.
- Merging same-named rooms into one folder.
- Returning an empty zip for a job with no photos.

## Open questions

None blocking. Deferred to later stages:

- Exact route path (`/jobs/:id/images.zip` vs `/jobs/:id/images/export`), the override
  flag's transport (query param vs header), and whether the `409` body should carry
  the pending count — **stage 6, implementation plan**. Settled there: the body
  omits the count because the native downloader cannot read non-2xx bodies.
- Whether Railway's edge proxy imposes a request timeout that a several-hundred-megabyte
  stream could hit. No `ReadTimeout`/`WriteTimeout` is set on the Echo server
  (`cmd/api/main.go`), so nothing in our code cuts the stream off, but the platform
  limit is unverified — **flag as a risk in stage 6; verify against a large job during
  stage 8a**.
- Whether the room-deletion cascade needs the image rows and the JSONB rewrite in one
  transaction, or whether the existing best-effort pattern is sufficient — **stage 6**.

## Out of scope

- Emailing, uploading, or otherwise delivering the zip to a carrier.
- Partial or filtered exports (by room, date, or selection).
- Including the PDF, line items, or job metadata in the zip.
- Persisting generated zips or exposing export history.
- A background sweeper for already-orphaned photos.
- Upload quotas and API rate limiting — tracked as
  [REC-25](https://linear.app/reclaimconstruction/issue/REC-25/limit-image-uploads-to-bound-r2-storage-cost).
- Enforcing room-name uniqueness.
- Changes to photo capture, upload, or display.
- Deleting R2 objects when a whole *job* is deleted. Image rows cascade via the
  foreign key, but the objects are already left in R2 today — a pre-existing gap,
  unchanged by this ticket.
