# REC-42 Implementation Plan — Moisture Readings

## Goal and scope

Add a dedicated, Room-scoped Moisture Readings history. Field users can view dated
groups, create or replace a complete date, carry the prior material list into a new
date, and edit or delete individual saved rows. The feature uses the normalized Room
model introduced by REC-43 and remains outside the REC-38 Job Report.

### Non-goals

- Do not change Daily Humidity Readings or reuse its job-level storage.
- Do not include Moisture Readings in report/PDF generation.
- Do not add material catalogs, thresholds, notes, photos, audit history, offline
  mutation queues, pagination, optimistic concurrency, or Android-only behavior.
- Do not add cross-Room querying or a general-purpose JSONB index.
- Do not introduce a new shared design-system primitive unless implementation proves
  an approved existing primitive cannot express the design.

## Existing and proposed behavior

### Existing foundation

- `rooms` is a first-class table owned by `jobs`; Job deletion cascades to Rooms.
- Job responses decorate Jobs with Room ID/name summaries from `db/queries/rooms.sql`.
- The mobile Room route shows line items and photos and obtains server state through
  TanStack Query.
- Authenticated API requests pass through Clerk middleware and use
  Handler → Service → Store/sqlc layering.
- Migrations through `000012` belong to REC-38 and REC-43.

### Proposed behavior

- Migration `000013` adds a non-null JSONB history document to each Room.
- Three nested API operations expose complete history, complete-Day replacement, and
  idempotent complete-Day deletion.
- Mobile uses one Room-scoped query for the Room summary, history, Day editor, and row
  edit sheet.
- Drafts and carry-forward remain local until an explicit save.
- Every write locks the Room, transforms the latest complete document, validates it,
  and replaces it atomically.

## End-to-end execution flow

### Read

```text
RoomScreen or MoistureReadingsScreen
└── useMoistureReadings(jobId, roomId)
    └── authenticated api.get(...)
        └── MoistureReadingsHandler.Get
            └── MoistureReadingsService.Get
                └── RoomMoistureReadingsStore.Get
                    └── sqlc.GetRoomMoistureReadings
                        └── PostgreSQL rooms.moisture_readings
```

The service validates the stored document, orders Days newest first, and derives
`day_count` and `latest_logged_date`. TanStack Query caches that canonical response for
all mobile consumers.

### Complete-Day replacement

```text
Day editor or row edit sheet
└── useSaveMoistureReadingDay(...).mutateAsync(day)
    └── authenticated PUT .../moisture-readings/:loggedDate
        └── MoistureReadingsHandler.ReplaceDay
            └── MoistureReadingsService.ReplaceDay
                ├── validate date, timezone, IDs, material, and percentage
                └── RoomMoistureReadingsStore.Mutate(service callback)
                    ├── BEGIN
                    ├── SELECT tenant-scoped Room FOR UPDATE
                    ├── validate current document and replace requested date
                    ├── UPDATE rooms.moisture_readings
                    └── COMMIT
```

On success, the mutation invalidates and awaits the shared History query. On failure,
the successful cached state and open draft remain intact.

### Complete-Day deletion

Deletion follows the same locked transaction path, removing one date key. A missing
date on an existing scoped Room succeeds with `204`. Removing one row while others
remain builds a replacement Day and uses `PUT`; removing the final saved row uses
`DELETE`.

## Architecture decisions

1. **Room-owned JSONB aggregate.** Store the entire small, unpaginated history in
   `rooms.moisture_readings`; arrays preserve row order and date keys provide Day
   identity.
2. **Service-owned document rules.** The service owns strict decoding, canonical
   validation, sorting, and replace/delete transformations.
3. **Store-owned transaction.** A dedicated store accepts a service-supplied mutation
   callback and invokes it between a tenant-scoped locked read and atomic write. The
   store knows transaction mechanics but not Moisture Reading domain rules.
4. **Complete-Day API boundary.** Both group editing and individual-row editing use
   the same whole-Day `PUT`; no row endpoint is added.
5. **Client-generated UUIDs.** New and copied draft rows receive their final UUIDs
   before submission, making retried `PUT` requests idempotent.
6. **Shared query, local drafts.** TanStack Query owns successful server state;
   React Hook Form/local state owns drafts. No optimistic cache mutation is needed.
7. **Independent Room query.** Moisture Readings loading does not expand
   `useRoomView`, so a failure does not block Room line items or photos.

## Ordered implementation steps

Each numbered step is one commit and must be reviewed and approved independently.

### Step 1 — Add Room Moisture Readings storage and API

**Outcome:** Every Room owns the approved empty-by-default JSONB document, ordinary
Room consumers continue selecting only metadata, and authenticated callers can read,
replace, and delete Room Moisture Reading Days through the complete API.

**Depends on:** None. REC-38 and REC-43 are already in the branch through migration
`000012`.

**Storage files**

Create:

- `db/migrations/000013_add_room_moisture_readings.up.sql`
- `db/migrations/000013_add_room_moisture_readings.down.sql`

Modify as generated or required:

- `db/queries/rooms.sql`
- `internal/store/models.go`
- `internal/store/rooms.sql.go`
- `internal/store/room_mutations.go`
- `internal/service/job.go`
- `internal/service/line_item.go`
- `internal/service/job_report.go`
- `internal/service/job_search_test.go`
- `internal/service/job_remove_room_test.go`
- `internal/service/job_report_test.go`

**Changes**

1. Add exactly the approved migration:

   ```sql
   ALTER TABLE rooms
     ADD COLUMN moisture_readings JSONB NOT NULL DEFAULT '{}'::jsonb,
     ADD CONSTRAINT rooms_moisture_readings_object_check
       CHECK (jsonb_typeof(moisture_readings) = 'object');
   ```

   The down migration drops the check and column. Do not add an index or data
   migration.
2. Replace `SELECT r.*` in `ListRoomsByJob` and `ListRoomsByJobs` with explicit Room
   metadata columns. Adapt every generated-type consumer to the distinct sqlc
   summary-row types: `JobService`, `LineItemService`, Job Report composition, and
   their store fakes/fixtures. Convert each generated result at the relevant service
   boundary rather than introducing a generic abstraction.
3. Change `InsertRoomAtEnd` to an execution-only insert without `RETURNING *`, because
   `RoomMutationStore.CreateRoom` uses only success/failure. Adapt that call site.
4. Change `LockRoomForDeletion` to return only the Room ID used to prove existence and
   acquire the lock. Do not load `moisture_readings` during Room deletion.
5. Regenerate sqlc output and verify no existing Job, line-item, report, Room-create,
   or Room-delete behavior changes.

The migration, metadata projections, generated-type adaptations, and API land together
because they form one backend capability. The schema addition is what causes explicit
metadata projections to produce new sqlc result types, so the migration cannot be
separated from those adaptations while keeping the repository green.

**Invariants and failure behavior**

- Existing and new Rooms receive `{}` without application initialization.
- General Room queries never transfer the history document.
- Job responses, Job Reports, line-item Room scoping, Room creation, and Room deletion
  retain their existing public behavior.
- Room and Job deletion continue removing owned history through relational ownership.

**Tests**

Run the existing Job, Job Report, line-item, Room creation/deletion, and integration
tests as regression coverage. Generated return-type changes must not cause test fakes
to diverge from their service interfaces.

#### Backend API implementation

**API files**

Create:

- `db/queries/moisture_readings.sql`
- `internal/store/moisture_readings.go`
- `internal/store/moisture_readings.sql.go` (generated by sqlc)
- `internal/service/moisture_readings.go`
- `internal/service/moisture_readings_test.go`
- `internal/handler/moisture_readings.go`
- `internal/integration/moisture_readings_test.go`

Modify:

- `cmd/api/main.go`

**Changes**

1. Add sqlc operations that:
   - return `moisture_readings` only when Room ID, Job ID, and Job tenant all match;
   - return and lock that document with `FOR UPDATE OF r` under the same scope; and
   - replace the document under the same scope and return the persisted JSON.
2. Regenerate sqlc output. Do not hand-edit generated query files.
3. Add `RoomMoistureReadingsStore` around the pool:
   - `Get` performs the scoped read;
   - `Mutate` begins a transaction, performs the locked scoped read, invokes the
     supplied transformation on the latest raw document, conditionally persists the
     returned document, and commits;
   - any read, transformation, write, or commit error rolls back;
   - a missing or inaccessible scoped Room remains distinguishable as `pgx.ErrNoRows`
     for service error mapping.
4. Add `MoistureReadingsService` with an injected clock and public `Get`,
   `ReplaceDay`, and `DeleteDay` operations. Keep one canonical document codec and
   validator. It must:
   - parse Job, Room, and tenant UUIDs without exposing malformed/inaccessible scope;
   - decode JSON numbers with lexical precision intact;
   - decode each row first as `map[string]json.RawMessage`, require the exact key set,
     and check key presence before typed decoding so a missing `percentage` is
     distinguishable from the required explicit `percentage: null`;
   - require a top-level object of canonical `YYYY-MM-DD` keys;
   - require every stored Day to contain a nonempty ordered array;
   - require each row to have exactly `id`, `material`, and `percentage`;
   - validate Room-wide UUID uniqueness, trimmed nonblank material, and percentage as
     `null` or an ordinary decimal from 0 through 100 with at most two decimal places;
   - trim submitted material before storing;
   - preserve duplicate material strings and array order;
   - sort response Days newest first and derive summary fields;
   - reject future dates using the required non-`Local` IANA timezone and injected
     clock;
   - reject a submitted row UUID already stored under another date as `ErrConflict`;
   - replace only the requested date from the latest locked document; and
   - treat deletion of a missing date as success while still validating the scoped
     Room's stored document.
5. Add `MoistureReadingsHandler`:
   - `Get` reads tenant/path scope and returns the approved History shape;
   - `ReplaceDay` uses `decodeStrictJSON` for a body containing exactly `time_zone`
     and `readings`, then returns the canonical saved Day with `200`;
   - `DeleteDay` returns `204`;
   - all methods use the existing service error mapper and response shape.
6. Wire one shared service/store instance and the three approved routes in
   `cmd/api/main.go` under authenticated `/api/v1`:
   - `GET /jobs/:jobId/rooms/:roomId/moisture-readings`
   - `PUT /jobs/:jobId/rooms/:roomId/moisture-readings/:loggedDate`
   - `DELETE /jobs/:jobId/rooms/:roomId/moisture-readings/:loggedDate`

**Invariants and failure behavior**

- A saved Day never has zero rows; `PUT` with an empty array is `400`.
- A row ID is unique across the complete Room document, while materials may repeat.
- A `PUT` is a complete replacement: omitted prior rows disappear and retained IDs
  stay stable.
- Concurrent writes to different dates serialize and retain both dates. Concurrent
  complete writes to the same date are last-write-wins.
- An invalid request or invalid resulting document performs no write.
- Corrupt stored content is an unexpected server failure and is never overwritten.
- Tenant, Job, and Room mismatches are `404`; row-ID reuse across dates is `409`.
- Room deletion removes the embedded history; Job deletion cascades through Rooms.

**Tests**

Add service tests through `MoistureReadingsService` with an in-memory implementation of
the persistence boundary only where controlled stored input or clock behavior is
required. Assert returned behavior and resulting aggregate state, never collaborator
call counts.

- Empty History has `day_count: 0`, `latest_logged_date: null`, and `days: []`.
- Multiple dates return newest first while duplicate materials and row order remain.
- Valid replacement trims material, preserves IDs/order, stores `null` percentages,
  and removes omitted rows.
- Date/timezone validation covers malformed/impossible dates, `Local`, unknown zones,
  the requester's current date, past dates, and future dates around a timezone
  boundary.
- Row validation separately covers missing `percentage`, explicit
  `percentage: null`, unknown fields, malformed/duplicate UUIDs, Room-wide cross-date
  UUID conflict, blank material, duplicate material, numeric bounds, numeric strings,
  exponent notation, and more than two decimal places.
- Invalid stored documents fail reads and mutations without replacement.
- Delete removes exactly one date and succeeds when that date is already absent.

Add HTTP integration coverage through the authenticated API:

- migration default and empty read;
- strict-body rejection for unknown/missing fields, malformed JSON, and trailing JSON;
- complete-Day create, identical retry, replacement, ordering, and canonical response;
- `409` for cross-date ID reuse without modifying either Day;
- idempotent deletion;
- mismatched Job/Room and cross-tenant reads/writes/deletes return `404`;
- concurrent `PUT`s to different dates leave both committed Days;
- public Room and Job deletion paths make owned history inaccessible.

**Verification**

```bash
sqlc generate
gofmt -w internal/store/room_mutations.go internal/store/moisture_readings.go internal/service/job.go internal/service/line_item.go internal/service/job_report.go internal/service/job_search_test.go internal/service/job_remove_room_test.go internal/service/job_report_test.go internal/service/moisture_readings.go internal/service/moisture_readings_test.go internal/handler/moisture_readings.go internal/integration/moisture_readings_test.go cmd/api/main.go
go test ./...
go vet ./...
golangci-lint run ./...
make build
make test-integration
```

After `sqlc generate`, verify that only expected generated files changed and
`git diff --check` passes.

**Commit message:** `Add room moisture readings`

### Step 2 — Build the mobile Moisture Readings data layer and interface

**Outcome:** Mobile has tested draft/carry-forward behavior and Room-scoped query
hooks, and users can enter the feature from a Room to view, add, edit, and delete
Moisture Readings with the approved failure and dirty-draft behavior.

**Depends on:** Step 1.

**Domain and server-state files**

Create:

- `mobile/lib/moistureReadings.ts`
- `mobile/lib/moistureReadings.test.ts`
- `mobile/lib/hooks/useMoistureReadings.ts`
- `mobile/lib/hooks/useSaveMoistureReadingDay.ts`
- `mobile/lib/hooks/useDeleteMoistureReadingDay.ts`

**Changes**

1. Define API types with one representation per concept:
   `MoistureReading`, `MoistureReadingDay`, `MoistureReadingHistory`, and the complete
   Day request. Preserve date-only strings and `number | null` percentages.
2. Define editable draft types with string percentages so blank and invalid input are
   representable without contaminating server-state types.
3. Add pure helpers that:
   - seed a selected existing Day with stable IDs and mark its date as locked;
   - otherwise choose the closest earlier saved Day, falling back to the earliest
     saved Day;
   - copy material/order/duplicates, clear percentages, and assign a new UUID to every
     copied row using an injected ID factory;
   - create one blank UUID-backed row when History is empty;
   - build a canonical request or field-addressable validation errors.
4. Reuse `resolveCalendarDay` and `resolveDeviceTimeZone`. Client validation rejects a
   missing, future, or invalid date; blank material; invalid percentage;
   duplicate/malformed UUID; and more than two decimal places. It trims material and
   converts blank percentage to `null`.
5. Use `expo-crypto` only at the boundary that supplies the ID factory. Do not make
   carry-forward or validation tests depend on nondeterministic IDs.
6. Add `moistureReadingsQueryKey(jobId, roomId)` and `useMoistureReadings` using the
   approved nested `GET`.
7. Add complete-Day `PUT` and Day `DELETE` mutations. On success, await invalidation
   of the exact shared query key. Do not optimistically rewrite History.

**Invariants and failure behavior**

- Existing saved rows retain IDs; copied and blank new rows receive new IDs.
- Carry-forward always uses saved History, never the current abandoned draft.
- The closest earlier date wins; only when none exists does the earliest available
  date supply materials.
- An unsaved draft with no rows cannot produce a `PUT`; it returns a client validation
  error requiring at least one material. An existing Day with no remaining rows is
  handled by the interface portion of this step through the delete hook.
- Hook errors remain `ApiError`/`AuthError` from the existing client; hooks do not
  replace global authentication ownership.

**Tests**

Through the pure public helpers:

- Empty History creates one blank row for local today.
- Closest-earlier and earliest-fallback selection use calendar date, not array order.
- Carry-forward preserves material order and duplicates, copies rows with empty prior
  percentages, clears all percentages, and assigns distinct deterministic test IDs.
- Selecting an existing Day preserves its IDs/values and reports that the Day exists
  so the interface can apply the context-specific date lock.
- Request construction trims material, preserves order/IDs, maps blank percentage to
  `null`, and accepts 0/100 and up to two decimals.
- Validation rejects future/impossible dates, empty rows, blank materials, malformed
  or duplicate IDs, numeric strings that do not match the accepted decimal grammar,
  values outside 0–100, and excess precision.

Straightforward TanStack Query wiring does not receive mock-based tests; the HTTP
integration contract is covered in Step 1 and UI behavior is exercised later in this
same step.

#### Interface implementation

**Interface files**

Move:

- `mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx` →
  `mobile/app/(app)/jobs/[id]/rooms/[roomId]/index.tsx`

Create:

- `mobile/app/(app)/jobs/[id]/rooms/[roomId]/moisture-readings/index.tsx`
- `mobile/app/(app)/jobs/[id]/rooms/[roomId]/moisture-readings/new.tsx`
- `mobile/components/MoistureReadingsForm.tsx`
- `mobile/components/MoistureReadingFields.tsx`
- `mobile/components/MoistureReadingDayCard.tsx`
- `mobile/components/MoistureReadingEditSheet.tsx`
- `mobile/maestro/moisture-readings/manage-moisture-readings.yaml`
- `mobile/maestro/moisture-readings/change-moisture-reading-date.yaml`

Modify:

- `mobile/app/(app)/_layout.tsx`
- `mobile/app/(app)/jobs/[id]/rooms/[roomId]/index.tsx`

**Changes**

1. Move the Room screen to the nested index route without changing its public URL or
   existing line-item/photo/delete behavior. Correct relative imports and register
   explicit stack entries for the Room index, History, and Day editor.
2. Add a compact Moisture Readings navigation row near the top of the Room content:
   - fetch independently through `useMoistureReadings`;
   - show unique Day count, latest formatted date when present, and a chevron;
   - show a zero-Day/no-latest empty summary;
   - expose retry/local error feedback without replacing the Room screen's main
     loading or error state; and
   - navigate to the current Job/Room History route.
3. Build the History screen with existing header, button, text, card, separator, and
   loading/error conventions:
   - Add Readings action;
   - one expanded Day card per returned Day, newest first;
   - ordered material rows with percentage plus `%` or an em dash;
   - duplicate materials rendered as separate rows keyed by UUID; and
   - tapping a row opens `MoistureReadingEditSheet` with its owning Day.

   Give each saved row a deterministic accessibility label containing its formatted
   date and one-based position so duplicate material names remain independently
   selectable.
4. Build `MoistureReadingsForm` using React Hook Form and a field array:
   - default to device-local today;
   - when that initial today already exists, load its saved group but keep the date
     picker enabled so another date remains reachable; lock after saving or after the
     user explicitly selects an existing date;
   - pass `maximumDate={new Date()}` and `clearable={false}` to `DateInput`, matching
     the existing Humidity Reading convention so future dates are not selectable and
     an empty date cannot be created from the UI;
   - seed from saved History via the domain helper defined earlier in this step;
   - support Add Material and row removal;
   - before every date change that would replace a dirty draft, ask whether to discard
     it regardless of whether the current or destination date is saved or unsaved;
     Cancel preserves both current date and draft;
   - after discard confirmation, reseed a destination date that is unsaved from saved
     History, or load a destination date that already exists and disable further date
     changes for the rest of that screen visit;
   - require confirmation before navigation that discards a dirty draft;
   - map client validation errors to the relevant date/material/percentage fields;
   - `PUT` a nonempty complete Day, or `DELETE` when editing an existing Day whose
     final row was removed;
   - keep the screen and draft open on failure; and
   - reset the form from the canonical server response before navigating back.
5. Keep a newly created unsaved draft at one or more rows: if all rows are removed,
   display the existing client validation requiring at least one material rather than
   issuing `PUT` or `DELETE` for a Day that does not exist.
6. Build `MoistureReadingEditSheet` from the existing bottom-sheet patterns:
   - show a read-only formatted date;
   - edit material and optional percentage locally;
   - Save replaces only the selected row in its cached Day and submits the complete
     remaining Day;
   - Delete asks for confirmation, then uses complete-Day `PUT` when siblings remain
     or Day `DELETE` when it was the final row;
   - close only after mutation success; and
   - retain inputs and sheet visibility on validation or network failure.
7. Keep feature-specific layout in feature components. Reuse `DateInput`, `ListCard`,
   `ListItem`, `Separator`, `Button`, header helpers, and bottom-sheet conventions;
   do not add an unapproved general-purpose UI primitive.
   Give every material input, percentage input, row-removal action, saved History row,
   sheet Save action, and sheet Delete action a deterministic accessibility label.
   Dynamic form labels include one-based row position; saved-row labels also include
   date and position so duplicate materials never create ambiguous Maestro selectors.
8. Add one deterministic Maestro flow that starts from a seeded Room and verifies:
   - navigation through the Room summary row;
   - a valid past Day fixture, inserted into the disposable local Room document before
     Maestro starts, appears through the public History UI with duplicate materials
     and one blank percentage;
   - newest-first display and `%`/em-dash formatting;
   - Add Readings defaults to today and the wired form carries the past fixture Day
     forward with cleared percentages without automating the iOS spinner;
   - saving today's carried-forward Day makes it appear above the past Day;
   - dirty-date and dirty-navigation discard confirmation;
   - individual edit and deletion; and
   - final-row deletion removing the Day and updating the Room summary.
9. Add a second deterministic Maestro flow for date transitions. Reset the disposable
   Room to one valid fixture Day dated two device-local calendar days before today,
   then:
   - open Add Readings on the unsaved today draft and change a field;
   - open the DateInput spinner and use a coordinate-based swipe on the day wheel to
     select yesterday, an unsaved destination;
   - verify the discard dialog, Cancel it, and assert the original date/draft remain;
   - repeat, accept discard, and assert yesterday is selected and reseeded from the
     saved fixture while date selection remains enabled;
   - dirty that unsaved draft, select the fixture's existing date with the same
     spinner interaction, and verify the discard dialog appears before replacement;
   - accept discard, assert the complete saved fixture Day loads, and assert date
     selection is disabled for the remainder of the visit.

   Calibrate and commit the coordinate swipe against the worktree's explicit iOS
   simulator UDID. Assert the displayed date after every spinner interaction so a
   simulator/date-picker change fails visibly rather than testing the wrong branch.

**Invariants and failure behavior**

- Room, History, and mutation query keys always include both Job and Room IDs.
- The Room summary is derived from the same canonical History response as the History
  screen; no duplicate summary state is introduced.
- Date strings are never passed through timestamp conversion for display or ordering.
- An existing date explicitly selected in the picker cannot be changed during that
  Day-editor visit; an existing today loaded automatically remains switchable until
  it is saved or another existing date is explicitly selected.
- Abandoned drafts never influence later carry-forward.
- Failed saves/deletes retain the last successful cached History and the user's local
  inputs. `AuthError` still belongs to the root session flow.
- The row edit sheet mutates no other row or date locally before server success.

**Tests and manual verification**

- Run all mobile pure tests from this step after UI wiring.
- Before Maestro, update the disposable local test Room's `moisture_readings` directly
  with one valid fixture Day dated one device-local calendar day before the run's
  today, using fixed row UUIDs. Direct database setup is test-only and must not add a
  product endpoint or test-only production code. Then run the flow against this
  worktree's backend, Metro server, build, seeded Room, and signed-in app. Reuse
  `mobile/maestro/sign-in.yaml` with the repository's test credentials when sign-in is
  needed.
- Reset fixture state separately for the date-transition flow, using a saved Day two
  device-local calendar days before today. Run its coordinate-based spinner swipes
  only against the explicit worktree simulator UDID and inspect the Maestro hierarchy
  and screenshot while calibrating the day-wheel coordinates.
- Exercise a forced API failure while the form and edit sheet contain unsaved values;
  confirm each remains open and retains its draft. This may be manual if the failure
  cannot be made deterministic without production-only code.
- Capture the Room summary, populated History, Day editor, and row edit sheet using
  `xcrun simctl io <explicit SIMULATOR_UDID> screenshot <temporary-path>` and inspect
  every image against the existing mobile interface design language. Never use
  `booted` as the target.

**Verification**

```bash
cd mobile
npm test -- --runInBand
npm run lint
npm run typecheck
```

Then, from the repository root:

```bash
go test ./...
go vet ./...
golangci-lint run ./...
make build
make test-integration
git diff --check
```

For interactive verification, use the `drive-ui` skill and the exact
`SIMULATOR_UDID` and `RCT_METRO_PORT` from `mobile/.env.development` after starting
this worktree's stack with `make ai-dev`, `npm run ai-start`, and `npm run ai-build`.

**Commit message:** `Build moisture readings mobile experience`

## Test strategy and traceability

Tests assert observable behavior through the narrowest meaningful public interface.
The database and clock are system boundaries; internal call ordering is not asserted.
UI wiring without meaningful standalone logic is verified through the running app
rather than mock-heavy component tests.

| Requirements | Verification surface | Step |
|---|---|---:|
| FR-1–FR-5 | Room screen + Maestro + explicit-UDID screenshots | 2 |
| FR-6–FR-12 | History API integration + History screen + Maestro | 1, 2 |
| FR-13–FR-20 | Service/API validation + mobile pure helpers | 1, 2 |
| FR-21–FR-35 | Mobile pure helpers + Day editor + management/date-transition Maestro flows | 2 |
| FR-36–FR-39 | Carry-forward pure tests + seeded-history Maestro flow | 2 |
| FR-40–FR-44 | Edit sheet + API integration + Maestro | 1, 2 |
| FR-45–FR-50 | API integration + mutation failure checks | 1, 2 |
| NFR-1–NFR-5 | Service/integration tests | 1, 2 |
| NFR-6–NFR-7 | lint/typecheck + accessibility-driven Maestro + screenshots | 2 |
| NFR-8–NFR-9 | full automated verification + migration/sqlc review | 1, 2 |

## Failure semantics and edge cases

| Case | Required handling |
|---|---|
| Empty Room history | Return/render zero Days and no latest date. |
| Duplicate material names | Preserve as independent UUID-backed rows in array order. |
| Empty percentage | Persist `null`; render an em dash. |
| Excess decimal precision or exponent | Reject before numeric conversion can round or normalize it. |
| Future date | Reject on client and server using the supplied IANA timezone. |
| Date picker | Set `maximumDate` and `clearable={false}` so future and empty dates are not selectable; still reject invalid/empty dates in request helpers. |
| Initial today already exists | Load today's saved group but keep the picker enabled so earlier dates remain reachable; lock after save or explicit selection of an existing date. |
| Existing date selected from a clean draft | Load complete saved Day and lock the date for that visit. |
| Dirty date changed to any destination | Confirm discard before changing state. Cancel preserves the current date/draft; acceptance then either reseeds an unsaved destination or loads and locks a saved destination. |
| Final saved row removed | Delete the complete Day rather than persist an empty array. |
| Final unsaved row removed | Block save until a material row exists; do not create/delete server state. |
| Retried identical `PUT` | Preserve client UUIDs and resulting document. |
| Row UUID used under another date | Return `409`; preserve the prior document and open draft. |
| Concurrent different-date writes | Serialize on Room and preserve both changes. |
| Concurrent same-date writes | Last committed complete Day wins. |
| Missing date on `DELETE` | Return `204` when the scoped Room exists. |
| Invalid/corrupt stored document | Return `500`; log details; never overwrite it. |
| Missing, mismatched, or inaccessible scope | Return `404` without disclosing ownership. |
| Mutation succeeds, refetch fails | Server success remains true; retain last successful cache and expose retry. |
| Room/Job deletion | Existing relational deletion removes owned history automatically. |

## Verification summary

Every commit must pass `git diff --check` and its step-specific commands. Before the
final feature review, run the complete Go unit/integration/build/lint checks, the
complete mobile Jest/lint/typecheck checks, Maestro acceptance, and explicit-UDID
screenshot inspection. Record exact failures rather than skipping blocked checks.

## Explicit assumptions

- The repository's local PostgreSQL/Docker integration environment and worktree iOS
  simulator are available during their respective verification steps.
- `expo-crypto`, React Hook Form, TanStack Query, DateInput, and the bottom-sheet
  dependency already present in the repository are sufficient; no package install is
  planned.
- Histories remain small enough for complete-document reads and writes.
- An empty unsaved draft is invalid client state; only a previously saved Day can be
  deleted by removing its final row.
- Existing global mutation error handling may supplement, but not replace, contextual
  form/sheet error feedback and draft preservation.

## Deferred and out of scope

- Relational Day/Reading tables, cross-Room analytics, and JSONB indexing.
- Report generation, exports, alerts, thresholds, and material catalogs.
- Pagination, background synchronization, offline queues, optimistic updates, audit
  history, and conflict-resolution UI.
- A separately addressable row-edit route.

## Upstream impact and carried risks

- Requirements, entities, data models, API contract, and high-level design already
  reflect normalized Rooms, Room-owned JSONB, client-generated UUIDs, complete-Day
  operations, and exclusion from Job Reports. No upstream artifact amendment is
  required by this plan.
- The store mutation callback is intentionally narrow but new to this codebase; its
  package placement and error propagation require close readability review.
- Step 1 intentionally combines migration/projection type churn with the API because
  together they deliver one complete backend capability and share sqlc generation and
  full backend verification.
- Moving the Room route one directory deeper changes relative imports and Expo Router
  registration while preserving the public URL; navigation and existing Room behavior
  require regression verification.
- The management Maestro flow uses direct disposable-database fixture setup for its
  initial past Day. A separate date-transition flow uses coordinate-based spinner
  swipes calibrated to the explicit acceptance simulator because Maestro has no
  semantic iOS spinner action. Interactive failure preservation may need a controlled
  local backend interruption if Maestro cannot deterministically produce a network
  error without test-only app code.
