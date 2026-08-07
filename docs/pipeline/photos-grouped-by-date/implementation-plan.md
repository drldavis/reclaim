# Implementation Plan — Photos grouped by date

**Ticket:** [REC-33](https://linear.app/reclaimconstruction/issue/REC-33/images-separated-by-date)
**Slug:** `photos-grouped-by-date`
**Upstream:** [`requirements.md`](./requirements.md) — requirements are referenced by number (R1…R21)
and never restated here.

Stages 2–5 (entities, data models, API, high-level design) were deliberately skipped; see
[`metaplan.md`](./metaplan.md). There is no schema change and no new component.

---

## Goal & non-goals

**Goal.** A room's photos are separated into per-day sections on screen and in the exported ZIP,
keyed on upload time (`images.created_at`).

**Non-goals.** EXIF/capture date, PDF export changes, filtering or collapsing by date, and any
change to upload/retry/reconcile/delete. Full list in `requirements.md` § Out of scope.

---

## Implementation overview

### Why this exists

An adjuster documents a job over several site visits. Today every photo in a room renders as one
undifferentiated grid, and the exported archive is one flat folder per room, so there is no way to
tell Monday's demo from Wednesday's without opening images one at a time.

### The two surfaces, and the one rule they share

Both surfaces bucket the same field — `images.created_at`, a UTC `TIMESTAMPTZ` — into calendar
days. They differ in **where the bucketing runs** and **which direction it orders**:

| | Room view | Export ZIP |
|---|---|---|
| Renders in | Mobile (TypeScript) | Go API |
| Knows the timezone | Yes — it is the device | No — must be told (`tz` query param) |
| Day order | Newest first (R2) | Oldest first (R11a) |
| Order within a day | Oldest first (R2a) | Oldest first |
| Date format | `Aug 6, 2026` (R3) | `2026-08-06` (R12) |

The opposite orderings are intentional and justified in `requirements.md` assumption 3. **Do not
"fix" one to match the other.**

### End-to-end flow

**Room view.**

```
useRoomPhotos(jobId, roomId)
  ├─ reconcileRoomPhotos(...)            → RoomPhoto[]   (unchanged)
  ├─ groupRoomPhotosByDate(photos, now)  → RoomPhotoDateGroup[]   NEW, newest day first
  ├─ flattenPhotoGroups(groups)          → RoomPhoto[]   NEW, the R2b sequence
  └─ selectViewerImageRecords(flattened) → ImageRecord[] (existing fn, new input)

RoomViewScreen
  ├─ <PhotoGrid groups={photoGroups} …/>      renders headers + tiles
  └─ <PhotoViewer images={viewerImageRecords} …/>   index-addressed, same order
```

**Export.**

```
Mobile usePhotoExport
  └─ GET /jobs/:jobId/images.zip?tz=America/Denver[&acknowledge_pending=true]
       └─ ImageHandler.ExportZip   parses tz → *time.Location, UTC on any failure
            └─ ImageService.PrepareExport(…, loc)
                 └─ ZipPath = "<Room>/<YYYY-MM-DD>/<Room>-NN.<ext>"
```

### Existing vs. proposed behavior

| Behavior | Today | After |
|---|---|---|
| Room grid | One flat wrap, Add tile first, photos ascending | Add tile, then per-day sections newest-first, ascending within |
| New photo appears | Bottom of grid | In today's group, which is topmost (R6) |
| Viewer order | The raw `roomPhotos` array | The flattened grouped sequence (R2b) |
| ZIP path | `Kitchen/Kitchen-01.jpg` | `Kitchen/2026-08-04/Kitchen-01.jpg` |
| Export request | `images.zip[?acknowledge_pending=true]` | same, plus a always-sent `tz` |

---

## Architecture decisions

Only decisions that constrain implementation.

**AD1 — One ordering, two consumers.** `useRoomPhotos` stops returning the ungrouped
`roomPhotos` array. It returns `photoGroups`, `viewerImageRecords`, and `photoCount`. The grid and
the viewer therefore cannot disagree about order, because there is no second ordering to derive.
This is the structural discharge of R8 / assumption 4 — the highest-risk defect in this ticket,
since a mismatched viewer index looks correct in any screenshot and in any single-day room.

**AD2 — The clock is injected.** `groupRoomPhotosByDate(photos, now)` takes `now` as a parameter
rather than calling `new Date()` internally. `now` is only needed to place in-flight photos in
"today" (R6). Injecting it is what makes R6/R7 testable without faking timers.

**AD3 — Grouping is pure and date helpers are separate.** Day-key and label logic lives in a new
`lib/photoDates.ts`; grouping lives with the other `RoomPhoto` logic in `lib/roomPhotos.ts`. Both
are dependency-free TypeScript (types only, no React, no React Native), which is what lets a plain
node-environment Jest test them without an RN transform.

**AD4 — The export's ascending order comes from the existing query, not a new sort.**
`ListImagesByJob` is already `ORDER BY created_at ASC` ([`db/queries/images.sql`](../../../db/queries/images.sql)).
Bucketing preserves that order, so date folders are emitted oldest-first and numbering ascends with
time (R11a, R18) with no sorting added. **Invariant: if that `ORDER BY` is ever removed, R11a and
R18 break silently.** Step 6's tests are what catch it.

**AD5 — Timezone failure is never an error.** Per R14 a missing, empty, or unparseable `tz`
falls back to `time.UTC` and still produces a valid archive. An export must not fail because a
device reported an odd zone name.

**AD6 — tzdata is embedded in the binary.** `import _ "time/tzdata"` in `cmd/api/main.go`. The
distroless base image is documented to ship tzdata, so this is belt-and-braces — but combined with
AD5 a missing tzdata would degrade *silently* to UTC, which is exactly the failure no one would
notice. ~450KB of binary is cheap against that.

---

## Ordered steps

### Step 1 — Date helpers

**Outcome.** Pure functions exist to turn a timestamp into a device-local day key and a display
label, and to report the device's IANA timezone.

**Depends on.** None.

**Files.** Create `mobile/lib/photoDates.ts`.

**Changes.**

1. `export function deviceTimeZone(): string` — `Intl.DateTimeFormat().resolvedOptions().timeZone`,
   returning `'UTC'` if it yields a falsy value (assumption 7). **This is the single source of the
   timezone for both surfaces** — see the invariant below.
2. `export function localDateKey(date: Date, timeZone: string): string` — returns `YYYY-MM-DD` in
   the given zone. Implement with
   `new Intl.DateTimeFormat('en-US', { timeZone, year: 'numeric', month: '2-digit', day: '2-digit' }).formatToParts(date)`
   and assemble the parts by `type`. Use `formatToParts`, not a formatted string, so the result
   does not depend on locale ordering.
   - It must take the zone as a parameter rather than reading `getFullYear()`/`getMonth()`/
     `getDate()`. Those accessors use the JS runtime's own local zone, which is a *different*
     mechanism from `deviceTimeZone()` — see the invariant below for why that split is a bug.
3. `export function formatDateHeader(dateKey: string): string` — `'2026-08-06'` → `'Aug 6, 2026'`
   (R3). Parse the key's own numeric parts; do **not** feed the key to `new Date()` and reformat,
   because `new Date('2026-08-06')` parses as UTC midnight and renders as the *previous* day for
   any negative UTC offset — the exact off-by-one this feature exists to prevent.

**Invariants and failure behavior.**

- `localDateKey` and `formatDateHeader` must round-trip the same calendar day. A photo showing
  `Aug 6, 2026` on screen must be the one filed under `2026-08-06` in the ZIP.
- **One timezone mechanism, not two.** Every day-bucketing decision on both surfaces must trace
  back to the *same* `deviceTimeZone()` result: the screen passes it to `localDateKey`, and Step 8
  sends that identical string to the server as `tz`. If instead the screen used the runtime's local
  accessors while `tz` carried the `Intl` value, the two would diverge exactly when `Intl` resolves
  to nothing — the screen would still render true local days while the ZIP was built in UTC, so a
  6:30pm Denver photo would read `Aug 6, 2026` on screen and land in `2026-08-07/` in the archive,
  with no error on either side. That silent disagreement is the specific failure R15 exists to
  prevent. With one source, a degraded `Intl` makes both surfaces show UTC days — still agreeing,
  which is what R15 actually requires.
- Neither function may throw on any `Date`.

**Tests.** See Step 7 (`photoDates.test.ts`).

---

### Step 2 — Group room photos by day

**Outcome.** `RoomPhoto[]` can be turned into ordered per-day groups, and back into the single flat
sequence the viewer indexes into.

**Depends on.** Step 1.

**Files.** Modify `mobile/lib/roomPhotos.ts`.

**Changes.**

1. Export the group type:
   ```ts
   export type RoomPhotoDateGroup = {
     dateKey: string;   // 'YYYY-MM-DD', stable React key
     label: string;     // 'Aug 6, 2026'
     photos: RoomPhoto[];
   };
   ```
2. `export function groupRoomPhotosByDate(roomPhotos: RoomPhoto[], now: Date, timeZone: string): RoomPhotoDateGroup[]`
   - A `ready` photo's key is `localDateKey(new Date(photo.imageRecord.createdAt), timeZone)`.
   - An `uploading` or `failed` photo has no server record yet, so its key is
     `localDateKey(now, timeZone)` — today (R6).
   - Sort groups by `dateKey` **descending** (R2). ISO keys compare correctly as strings.
   - Within a group: `ready` photos first, ordered by `imageRecord.createdAt` ascending (R2a);
     then non-`ready` photos in their existing relative order (R6).
   - **Compare timestamps numerically**, not lexicographically:
     `new Date(a.imageRecord.createdAt).getTime() - new Date(b.imageRecord.createdAt).getTime()`.
     `createdAt` is a *string* on `ImageRecord`, and string comparison is only correct while every
     value carries an identical UTC offset. If one row ever serializes as
     `2026-08-06T23:00:00-06:00` and another as `2026-08-07T02:00:00Z`, a lexicographic sort puts
     them in the wrong order within the day while `dateKey` — built from a parsed `Date` — stays
     correct, so the photos sit in the right group in the wrong order and R2a fails silently.
   - Empty input returns `[]` (R10).
3. `export function flattenPhotoGroups(groups: RoomPhotoDateGroup[]): RoomPhoto[]` —
   `groups.flatMap(g => g.photos)`. This is the R2b sequence and the **only** sequence the viewer
   may be built from (AD1).

**Invariants and failure behavior.**

- Grouping never mutates its input and never constructs a new `ImageRecord`. It only reorders
  existing objects, which is what keeps R21 true — no `url` or `id` changes, so no thumbnail
  reloads or flashes.
- A `ready` photo whose `createdAt` falls on today must land in the *same* group an in-flight
  photo does, so a confirming upload never jumps groups (R7).
- Sorting must be stable so equal timestamps keep insertion order.

**Tests.** See Step 7 (`roomPhotos.test.ts`).

---

### Step 3 — Hook exposes groups, not a flat array

**Outcome.** `useRoomPhotos` returns grouped photos and a viewer sequence derived from those same
groups; the ungrouped array is no longer part of its surface (AD1).

**Depends on.** Step 2.

**Files.** Modify `mobile/lib/hooks/useRoomPhotos.ts`.

**Changes.**

1. After the existing `reconcileRoomPhotos` call, compute
   `const photoGroups = groupRoomPhotosByDate(roomPhotos, new Date(), deviceTimeZone());`
2. Compute `const viewerImageRecords = selectViewerImageRecords(flattenPhotoGroups(photoGroups));`
3. Change the return object: replace `roomPhotos` with `photoGroups`, `viewerImageRecords`, and
   `photoCount` (the flattened length — the room-delete confirmation copy needs a count).
4. Leave `addPhoto`, `retryPhotoUpload`, `deletePhoto` and every existing cache-write and
   invalidation exactly as they are.

**Invariants and failure behavior.**

- `roomPhotos` must **not** remain on the returned object. Leaving it there re-opens the
  possibility of the grid and the viewer being fed different orders, which is the whole point of
  AD1.
- No new query, query key, or refetch (R20).

---

### Step 4 — Render date sections in the grid

**Outcome.** The room grid shows a header per day, with the Add tile pinned above all of them.

**Depends on.** Step 2.

**Files.** Modify `mobile/components/PhotoGrid.tsx`.

**Changes.**

1. Change the prop `photos: RoomPhoto[]` to `groups: RoomPhotoDateGroup[]`.
2. Render the Add tile once, above all groups, in its own row (R5). It is no longer the first tile
   of the photo wrap.
3. For each group in order: render the `label` as a header, then that group's tiles in a
   `flex-row flex-wrap` exactly as today. Key each section on `dateKey`.
4. Headers must read as subordinate to the screen's existing `PHOTOS` section header
   ([`[roomId].tsx:256`](../../../mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx#L256)), which is
   uppercase micro text with wide tracking. Use a smaller-weight treatment — not another uppercase
   micro label — so the hierarchy is legible. This is the one open question from requirements;
   resolve it here and confirm by screenshot.
5. `PhotoTile` is unchanged.

**Invariants and failure behavior.**

- With zero groups, render only the Add tile — no headers, no empty sections (R10).
- Tile sizing must stay `w-1/3` with the existing `-m-1` / `p-1` spacing so the grid metrics do not
  shift; each group is its own wrap row set.

---

### Step 5 — Wire the room screen

**Outcome.** The room view passes groups to the grid and the grouped sequence to the viewer.

**Depends on.** Steps 3, 4.

**Files.** Modify `mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx`.

**Changes.**

1. Destructure `photoGroups`, `viewerImageRecords`, `photoCount` from `useRoomPhotos`.
2. Delete the screen-level `selectViewerImageRecords(roomPhotos)` call and its now-unused import —
   the hook supplies the records (AD1).
3. Pass `groups={photoGroups}` to `PhotoGrid`.
4. `handleDeleteRoom` uses `photoCount` instead of `roomPhotos.length`.
5. `handleOpenPhoto` and `handleDeletePhoto` keep working against `viewerImageRecords` unchanged.

**Invariants and failure behavior.**

- `handleOpenPhoto` finds the tapped photo by `findIndex` over `viewerImageRecords`. Since both the
  grid and that array now come from one sequence, the found index is the on-screen position (R8).

---

### Step 6 — Date folders in the export

**Outcome.** The ZIP nests a date folder under each room folder, computed in a caller-supplied
timezone.

**Depends on.** None (independent of steps 1–5).

**Files.** Modify `internal/service/image_export.go`, `internal/handler/image.go`,
`cmd/api/main.go`.

**Changes.**

1. `image_export.go` — change the signature to
   `PrepareExport(ctx context.Context, tenantID, jobID string, acknowledgePending bool, loc *time.Location)`.
   First statement: `if loc == nil { loc = time.UTC }` (AD5).
2. `image_export.go` — at the entry-building loop
   ([line 159](../../../internal/service/image_export.go#L159)), compute
   `dateFolder := image.CreatedAt.Time.In(loc).Format("2006-01-02")` and change `ZipPath` to
   `fmt.Sprintf("%s/%s/%s-%02d%s", folderName, dateFolder, folderName, i+1, ext)`.
   `i` remains the index across the whole room bucket, so numbering stays continuous (R18).
3. `image_export.go` — leave bucketing, `sanitizeExportName`, the `usedFolderNames`
   de-duplication, the `Unassigned` bucket, and `ExportPlan.Filename` untouched. R16 and R17 are
   satisfied by the date segment sitting *below* the already-computed `folderName`.
4. `handler/image.go` `ExportZip` — read the zone next to the existing `acknowledge_pending` read:
   ```go
   loc := time.UTC
   if name := c.QueryParam("tz"); name != "" {
       if parsed, err := time.LoadLocation(name); err == nil {
           loc = parsed
       }
   }
   ```
   Pass `loc` to `PrepareExport`. No new error path (R14).
5. `cmd/api/main.go` — add the blank import `_ "time/tzdata"` (AD6).

**Invariants and failure behavior.**

- A `tz` that fails to load must produce a **successful** UTC-grouped archive, never a 4xx/5xx
  (R14, AD5).
- `time.LoadLocation` rejects names containing `..` and absolute paths, so the user-supplied value
  is not a path-traversal vector. Do not add manual sanitization that would reject valid IANA names.
- Ascending emission (R11a) is inherited from the store query — see AD4. Do not re-sort.
- **R11a is scoped to within a room folder.** The archive as a whole is bucketed by room in
  `jobs.rooms` JSONB order ([lines 122–134](../../../internal/service/image_export.go#L122-L134)),
  which R17 depends on, so entries are *not* globally chronological across the whole ZIP and are
  not meant to be. Assert ascending order within one room, never across the archive.

**Tests.** See Step 7 (Go).

---

### Step 7 — Tests

**Outcome.** The grouping rules and the export paths are covered by automated tests.

**Depends on.** Steps 1–6.

#### 7a — Jest for `mobile/lib`

**Files.** Create `mobile/jest.config.js` and `mobile/tsconfig.test.json`; modify
`mobile/package.json`.

**Changes.**

1. Add dev dependencies `jest`, `ts-jest`, `@types/jest`. **Use `ts-jest`, not `jest-expo`** — the
   modules under test import types only, so no React Native transform is needed, and avoiding the
   RN preset keeps Jest from colliding with the NativeWind babel setup in `metro.config.js`.
2. **Create `mobile/tsconfig.test.json` — a bare `preset: 'ts-jest'` cannot work in this repo.**
   `mobile/tsconfig.json` extends `expo/tsconfig.base`, which sets `"module": "preserve"`,
   `"moduleResolution": "bundler"`, `"customConditions": ["react-native"]`, and `"noEmit": true`.
   Those are mutually constraining, so the failure is deterministic, not a possibility:
   - leaving `module: "preserve"` makes Jest's CommonJS runtime throw
     `Cannot use import statement outside a module`;
   - forcing `module: "commonjs"` while `moduleResolution: "bundler"` is inherited raises
     `TS5095: Option 'bundler' can only be used when 'module' is set to 'preserve' or to 'es2015' or later`;
   - dropping to `moduleResolution: "node"` then trips `TS5098` on the inherited
     `customConditions`.

   The config must extend `./tsconfig.json` and override **all four**: `module: "commonjs"`,
   `moduleResolution: "node"`, `noEmit: false`, and `customConditions: []`.
3. `jest.config.js`: `testEnvironment: 'node'`, `testMatch: ['<rootDir>/lib/**/*.test.ts']`, and a
   `transform` entry pointing `ts-jest` at `tsconfig.test.json`
   (`['ts-jest', { tsconfig: 'tsconfig.test.json' }]`).
4. Set the timezone for the whole run so local-time assertions are deterministic:
   `process.env.TZ = 'America/Denver'` at the top of `jest.config.js`. Denver is deliberate — a
   negative UTC offset is what exposes the evening off-by-one.
5. `package.json`: add `"test": "jest"`.

**Invariants and failure behavior.**

- **Adding the `test` script activates a CI gate that already exists.**
  [`.github/workflows/ci.yml:57`](../../../.github/workflows/ci.yml#L57) runs
  `npm test --if-present`, which is a silent no-op today only because no `test` script exists. From
  the moment step 5 lands, these tests gate every PR. That is intended — see Deferred / out of
  scope — but it means a broken Jest config turns a green pipeline red, so step 2 is not optional
  polish.
- `mobile/tsconfig.json` includes `**/*.ts`, so the new `.test.ts` files are also checked by
  `npm run typecheck` ([`ci.yml:54`](../../../.github/workflows/ci.yml#L54)). They must type-check
  under the *main* config too, not only under `tsconfig.test.json`.

#### 7b — Mobile test cases

All are pure-function tests through the exported interface; no mocks (the clock is injected per
AD2, so nothing needs faking).

**Create `mobile/lib/photoDates.test.ts`:**

| Case | Requirement |
|---|---|
| `localDateKey` of `2026-08-07T00:30:00Z` is `'2026-08-06'` under `TZ=America/Denver` | R1, evening criterion |
| `localDateKey` zero-pads single-digit months and days | R1 |
| `formatDateHeader('2026-08-06')` is `'Aug 6, 2026'` | R3 |
| `formatDateHeader` on a first-of-month key does not shift a day | R3, Step 1 note |

**Create `mobile/lib/roomPhotos.test.ts`** (add to, do not replace, coverage of existing exports):

| Case | Requirement |
|---|---|
| Photos across three days produce three groups, newest `dateKey` first | R2 |
| Photos within a group are ascending by `createdAt` | R2a |
| `flattenPhotoGroups` yields newest-day-ascending, then next-day-ascending | R2b |
| All photos on one day still produce one labelled group | R4 |
| An `uploading` photo is placed in today's group, after that group's `ready` photos | R6 |
| A `failed` photo is placed the same way as an `uploading` one | R6 |
| A `ready` photo created today shares a group with an in-flight photo | R7 |
| **Viewer index composition (R8).** With ≥2 groups *and at least one in-flight photo in the topmost group*, `selectViewerImageRecords(flattenPhotoGroups(groups)).findIndex(r => r.id === targetId)` equals the target's rank among **ready** tiles in render order. Target the last ready photo of the middle group. | R8 |
| Empty input produces no groups | R10 |
| Grouping returns the same `ImageRecord` object references it was given | R21 |

#### 7c — Go test cases

**Files.** Modify `internal/service/image_export_test.go`, `internal/handler/image_export_test.go`.

Extend the existing `exportFakeStore` suite. **Two helper changes come first — every new case below
is blocked until they land:**

1. `exportImage(roomID, objectKey, contentType)`
   ([line 548](../../../internal/service/image_export_test.go#L548)) sets no `CreatedAt`, so every
   existing fixture carries the zero `pgtype.Timestamptz` and would produce
   `Kitchen/0001-01-01/…` after Step 6.2. Add a `createdAt time.Time` parameter and set
   `CreatedAt: pgtype.Timestamptz{Time: createdAt, Valid: true}`. Update all existing call sites.
2. `requireExportPlan` ([line 558](../../../internal/service/image_export_test.go#L558)) calls
   `PrepareExport(ctx, tenantID, jobID, true)` and must pass a `*time.Location` after the Step 6.1
   signature change. Give it a location parameter, or default it to `time.UTC` and add a variant
   that takes one.

**Three existing subtests assert full `ZipPath` strings built by `PrepareExport` and will fail
until updated for the new path shape.** This is the intended signal, but all three must be
expected — an implementer who is told to expect one will assume the other two are their own bug:

| Subtest | Location |
|---|---|
| `"duplicate room names remain separate"` | [lines 155–158](../../../internal/service/image_export_test.go#L155-L158) |
| `"generated suffix does not collide with a literal room name"` | [lines 189–202](../../../internal/service/image_export_test.go#L189-L202) |
| `"entries retain created order and use content type extension"` | [lines 240–243](../../../internal/service/image_export_test.go#L240-L243) |

The `TestWriteExportZip` cases (lines 402+) construct `ExportPlan` values with literal `ZipPath`s
directly instead of going through `PrepareExport`, so they are **not** affected and must not be
changed.

| Case | Requirement |
|---|---|
| A room with photos on two days yields `Kitchen/2026-08-04/…` and `Kitchen/2026-08-05/…` | R11 |
| Entries are emitted oldest-day-first and `Kitchen-01` is in the oldest folder | R11a, R18 |
| Numbering continues across date folders (second folder starts above `01`) | R18 |
| Date folder is ISO `YYYY-MM-DD` | R12 |
| `created_at` of `2026-08-07T00:30:00Z` with `America/Denver` files under `2026-08-06` | R13, evening criterion |
| A `nil` location groups in UTC and still returns a plan | R14, AD5 |
| The `Unassigned` bucket gets date folders too | R16 |
| Duplicate room names keep `Kitchen (2)/<date>/…` — dedup above the date segment | R17 |
| Handler: an unparseable `tz` returns 200 with a valid UTC-grouped archive | R14 |
| Handler: a valid `tz` reaches the plan's paths | R13 |

---

### Step 8 — Send the device timezone on export

**Outcome.** The exported ZIP is grouped in the same zone the user just saw on screen.

**Depends on.** Steps 1, 6.

**Files.** Modify `mobile/lib/hooks/usePhotoExport.ts`.

**Changes.**

1. Replace the string-concatenated query in `download()`
   ([line 47](../../../mobile/lib/hooks/usePhotoExport.ts#L47)) with `URLSearchParams`: always set
   `tz` to `deviceTimeZone()`, and set `acknowledge_pending=true` only when acknowledging.
2. Build the path as `/jobs/${jobId}/images.zip?${params.toString()}`.

**Invariants and failure behavior.**

- The existing 409 → confirm → retry flow must be unchanged; `tz` is present on both the first
  and the acknowledged request (R15).

---

## Test strategy

Tests are derived from `requirements.md`, not from the code being written, and every case above
runs through a module's public exports. Test doubles appear only at system boundaries: the Go suite
uses the existing `exportFakeStore` (database) and object-store fake, and the mobile suite uses
none at all, because AD2 injects the clock rather than mocking it. No internal collaborator is
faked, so a rename inside `roomPhotos.ts` or `image_export.go` cannot break a test that should
still pass.

The requirement-to-step traceability is the tables in Step 7. Requirements with no test row are
covered structurally or visually:

| Requirement | How it is discharged |
|---|---|
| R5 (Add tile above groups) | Step 4; screenshot check |
| R9 (deleting last photo drops the header) | Follows from R10 + grouping purity; screenshot check |
| R15 (client always sends `tz`) | Step 8; verified in the manual export check |
| R19 (no migration) | No file under `db/migrations/` is touched |
| R20 (no new request) | Step 3 adds no query or key |
| R21 (no thumbnail reload) | Step 2 invariant + the object-reference test in 7b |

---

## Failure semantics and edge cases

| Case | Handling |
|---|---|
| `tz` absent, empty, or unparseable | Fall back to `time.UTC`; export still succeeds (R14, AD5) |
| `Intl…timeZone` returns nothing on device | `deviceTimeZone()` returns `'UTC'` (Step 1) |
| Screen left open across local midnight | Groups re-derive on the next render; a stale "today" group self-corrects. No timer is added — R3 uses absolute labels precisely so nothing needs recalculating on a schedule |
| Upload confirms and gains a real `created_at` | Lands in today's group, the same one R6 placed it in — no jump (R7) |
| Upload started before midnight, confirms after | The tile moves from the old today-group to the new one. Accepted: rare, and the photo is genuinely on the new day per `created_at` |
| Photo deleted from a single-photo group | Group disappears with it (R9) |
| Room with photos but all in-flight | One group, today, all tiles non-`ready` |
| Images whose room was deleted | `Unassigned` bucket, date-grouped identically (R16) |
| Two rooms with the same name | `Kitchen` / `Kitchen (2)`, each with its own date folders (R17) |

---

## Verification

**Backend** (repo root):

```bash
go vet ./...
go test ./...
go build ./...
```

**Mobile** (`cd mobile`):

```bash
npm test
npm run typecheck
npx expo lint
```

`npm run typecheck` is not optional: it is a CI step
([`ci.yml:54`](../../../.github/workflows/ci.yml#L54)), and Step 3's changed return shape plus Step
5.2's removed import are exactly what `tsc --noEmit` catches and `expo lint` does not —
`eslint-config-expo` disables `no-undef` for TypeScript.

**Manual — required before calling this done.** Follow the worktree run sequence in
`mobile/CLAUDE.md` (`make ai-dev` → `npm run ai-start` → `npm run ai-build` → `npm run ai-launch`),
and use this worktree's `SIMULATOR_UDID` from `mobile/.env.development` on every command:

1. Open a room with photos spanning at least two days. Confirm headers read `Aug 6, 2026`, newest
   day on top, Add tile above all of them.
   - Seeding two days needs `created_at` values in the past. The API assigns them at presign, so
     back-date existing rows directly in the worktree database rather than trying to produce them
     through the UI.
2. **Tap the last photo of the middle group** and confirm the viewer opens on that exact photo
   (R8). A single-day room cannot catch this bug — the room must span two or more days.
3. Add a photo; confirm it appears in the top group and does not jump when the upload completes.
4. Export the job; confirm the archive contains `<Room>/<YYYY-MM-DD>/` folders matching the
   on-screen days, with `-01` in the oldest folder.
5. `xcrun simctl io <UDID> screenshot …` and compare the header treatment against
   `docs/planning/mobile-interface-design.md`.

---

## Explicit assumptions

1. All ten assumptions in `requirements.md` carry forward unchanged.
2. `ts-jest` resolves the project's `tsconfig.json` (which extends `expo/tsconfig.base`) without
   further configuration. If it does not, the fix is a minimal inline `tsconfig` for tests, not
   switching to `jest-expo` — see carried risks.
3. The `RoomPhoto` union in `roomPhotos.ts` is unchanged; grouping reads `status` and
   `imageRecord.createdAt` only.
4. `ImageRecord.createdAt` is an ISO-8601 string that `new Date()` parses correctly. It is
   serialized from a Go `TIMESTAMPTZ`, so it carries an offset.
5. No other caller of `useRoomPhotos` exists — the room screen is the only one, so removing
   `roomPhotos` from its surface (AD1) breaks nothing else.

---

## Deferred / out of scope

- **CI gating is not deferred — it is automatic.** An earlier draft of this plan claimed the tests
  "run locally but do not gate PRs." That was wrong.
  [`ci.yml:57`](../../../.github/workflows/ci.yml#L57) already runs `npm test --if-present` in the
  mobile job; it is a no-op today purely because `mobile/package.json` has no `test` script. Adding
  one in Step 7a.5 turns the existing step live, at no extra scope. The suite gates PRs from the
  moment it lands, and no `ci.yml` edit is needed or wanted.
- No test runner for React Native *components* — `PhotoGrid`'s rendering is verified by screenshot,
  not by a rendering test. Only `lib/` pure functions get Jest.
- Everything in `requirements.md` § Out of scope.

---

## Carried risks and open verification questions

1. ~~`ts-jest` against the Expo tsconfig may need overrides.~~ **Resolved by plan critique** — the
   required overrides are now specified exactly in Step 7a.2. It was never a "maybe": the inherited
   `expo/tsconfig.base` settings make the failure deterministic.
2. **Seeding multi-day photos for manual verification requires touching the worktree database
   directly**, since `created_at` is server-assigned. Step 2 of the manual checklist is the one
   that actually validates R8, so it must not be skipped for being inconvenient.
3. **AD4 is an unguarded coupling to a SQL `ORDER BY`.** The Go tests in 7c assert the resulting
   order, so a change to the query fails them — but the connection is not obvious from
   `image_export.go` alone. The AD4 note is the mitigation.
4. **The header typography (Step 4.4) is the one unresolved design question** carried from
   requirements. It cannot be settled without the screenshot check.

---

## Upstream impact

None. No requirement in `requirements.md` was changed, weakened, or reinterpreted while writing
this plan, and no upstream artifact needed an edit.
