# Requirements — Photos grouped by date

**Ticket:** [REC-33 — Images separated by date](https://linear.app/reclaimconstruction/issue/REC-33/images-separated-by-date)
**Slug:** `photos-grouped-by-date`

## Feature

Separate a room's photos into per-day sections — in the room view on screen, and in the
exported photo ZIP — using the date each photo was uploaded.

## Goal

An adjuster documenting a job over several site visits can tell at a glance which photos came
from which day, both while working in the app and in the archive they hand off. Today both
surfaces present one undifferentiated pile per room.

### Non-goals

- Grouping by **capture** date (EXIF). Considered and rejected: it needs a new `taken_at` column,
  a migration, an API field, and EXIF extraction on both the camera and library paths. Upload
  date is what this ticket delivers.
- Any change to how photos are stored, uploaded, presigned, confirmed, or deleted.
- Filtering, collapsing, or selecting photos by date.

## Requirements

### Room view

| # | Requirement |
|---|-------------|
| R1 | Photos in the room view are grouped into sections by the calendar day of their upload time (`images.created_at`), computed in the **device's local timezone**. |
| R2 | **Groups are ordered newest day first** — the most recent day sits at the top, directly under the "Add" tile, so an active site visit needs no scrolling. |
| R2a | **Within a group, photos stay oldest first**, so each day reads in the order it was shot. The two directions are deliberately opposite; see assumption 3. |
| R2b | The resulting flat sequence is therefore: newest day's photos ascending, then the next-newest day's photos ascending, and so on. R8 depends on this exact sequence. |
| R3 | Each group is preceded by a header showing the absolute date, formatted `Aug 6, 2026`. No relative labels ("Today"/"Yesterday"). |
| R4 | The header is shown even when every photo falls on the same day — one group is not a special case. |
| R5 | The "Add" tile renders above all date groups and keeps a fixed position as groups appear and disappear. Under R2 it therefore sits directly above the newest day's group. |
| R6 | Photos that are still uploading, or that failed to upload, render inside the group for the **current local day**, after that group's confirmed photos. If no group for today exists yet, one is created. Under R2 that group is the topmost one, so a newly added photo appears near the top of the grid — a deliberate change from today's append-at-the-bottom behavior. |
| R7 | A confirmed upload must not cause its tile to move between groups — R6 places it in the same group `created_at` will. |
| R8 | Tapping a photo opens the full-screen viewer on that photo, and the viewer's swipe order matches the on-screen grouped order exactly. |
| R9 | Deleting the last photo of a group removes that group's header along with it. |
| R10 | A room with no photos shows only the "Add" tile and no headers — unchanged from today. |

### Photo export (ZIP)

| # | Requirement |
|---|-------------|
| R11 | Each room folder in the archive gains a date folder level: `<Room>/<YYYY-MM-DD>/<Room>-NN.<ext>`. |
| R11a | **Archive entries are written in ascending chronological order** — oldest day first, and oldest photo first within each day. This is the opposite of the screen's group order (R2), and deliberately so; see assumption 3. |
| R12 | Date folders are named in ISO `YYYY-MM-DD` form so a file browser sorts them chronologically, in the same ascending direction the entries are written. |
| R13 | The date is computed in a timezone supplied by the client as an IANA name (e.g. `America/Denver`) via a query parameter on `GET /jobs/:jobId/images.zip`. |
| R14 | If that parameter is absent, empty, or not loadable as a location, the server falls back to UTC and still produces a valid archive. A bad timezone never fails an export. |
| R15 | The mobile client sends its device timezone on every photo-export request, so the ZIP's date folders match the headers the user just saw on screen. |
| R16 | The `Unassigned` bucket — images whose room was deleted — is date-grouped by the same rule as real rooms. |
| R17 | Existing room-folder de-duplication (`Kitchen`, `Kitchen (2)`) is preserved and applies at the room level, above the date segment. |
| R18 | Photo numbering continues across the whole room, rather than restarting inside each date folder, so no two files within a room share a filename. |

### Non-functional

| # | Requirement |
|---|-------------|
| R19 | No schema change and no migration. `created_at` is already `TIMESTAMPTZ` and already returned by the images API. |
| R20 | Room-view grouping is a pure transformation of already-fetched data — it introduces no new network request and no new query key. |
| R21 | Grouping must not change any image URL or cache key, so thumbnails already painted on screen do not reload or flash. |

### Success criteria

- A room with photos uploaded across three days renders three headers, **newest day at the top**,
  with each day's photos beneath its own header in shooting order.
- Adding a photo to that room places it in the top group, after that group's existing photos, and
  it does not move when the upload confirms.
- Tapping the *last* photo of the *middle* group opens the viewer on that exact photo — the check
  that catches a grouped grid paired with an ungrouped viewer index (assumption 4). A room with
  only one date group cannot catch this, so the test must span at least two.
- Exporting that same job produces `Kitchen/2026-08-04/`, `Kitchen/2026-08-05/`,
  `Kitchen/2026-08-06/` — the same split, and the same days, as the headers on screen, with
  entries written oldest-first and `Kitchen-01` in the oldest folder.
- **The evening case:** a photo uploaded at 6:30pm in Denver (00:30 UTC the following day)
  appears under `Aug 6, 2026` in the room view *and* in `Kitchen/2026-08-06/` in the ZIP.
- Exporting with no timezone parameter still yields a valid archive, grouped in UTC.

## Explicit assumptions

Each of these was raised and confirmed rather than assumed silently.

1. **Upload date, not capture date.** `created_at` is set at presign time, so it reflects when
   the upload began, not when the shutter fired. A batch imported days after a site visit groups
   under the import day. Accepted.
2. **Timestamps stay UTC in the database.** Nothing about storage changes. Local-time conversion
   happens at render time on both surfaces; the server is *told* the timezone precisely because
   its rendering (the ZIP folder names) happens outside the client.
3. **The two surfaces order dates in opposite directions, on purpose.**
   - *Screen* (R2): newest day first. This is an ergonomic call — during an active site visit
     the day you are adding to should be under your thumb, not at the end of a long scroll.
     Photos within a day still ascend so each visit reads in shooting order.
   - *ZIP* (R11a): oldest day first. A file listing has no "under your thumb" — it has sort
     order. ISO folder names sort ascending everywhere, and photo numbering is continuous
     across the room (R18), so emitting newest-first would put the highest numbers
     (`Kitchen-07`…) in the folder a browser shows first. Ascending keeps the folder order and
     the numbering agreeing.

   The cost of the divergence is that "newest first" is not a single rule stated once; it holds
   on screen only. Both directions are pinned by requirements so neither is inferred.
4. **The viewer's index order must be derived from the same grouped sequence the grid renders.**
   The viewer is driven by position, so a grouped grid paired with an ungrouped index list would
   open the wrong photo. This is a correctness constraint, not a preference.
5. **Two date formats on purpose:** `Aug 6, 2026` on screen for readability, `2026-08-06` in the
   ZIP so folders sort correctly. They denote the same day.
6. **Photo numbering stays continuous across a room** (`Kitchen-04.jpg` may be the first file in
   the second date folder). This keeps every filename in a room unique, so flattening the archive
   never collides.
7. **The device timezone comes from `Intl.DateTimeFormat().resolvedOptions().timeZone`**, already
   available in Hermes — no new dependency. Falls back to UTC if it yields nothing.
8. **The demo-sheet PDF export is untouched.**
9. **The full-screen viewer gains no date caption.**
10. **Job-level photos** (the `"job"` room sentinel) are unaffected; this is the room view.

## Open questions

- The exact typographic treatment of the date headers — they sit beneath the existing
  `PHOTOS` section header, which uses uppercase micro text, so they need to read as subordinate
  to it rather than competing with it. Resolved during implementation and confirmed by
  screenshot against `docs/planning/mobile-interface-design.md`.

## Out of scope

- EXIF / capture-date extraction and a `taken_at` column.
- Date grouping in the demo-sheet PDF.
- Filtering or collapsing photos by date, or jump-to-date navigation.
- Reordering or re-dating a photo after upload.
- Any change to the upload, retry, reconciliation, or delete flows.
