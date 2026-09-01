# Implementation Plan — Daily Humidity Readings

- **Project:** Daily Humidity Readings
- **Slug:** `daily-humidity-readings`
- **Upstream artifacts:** [`requirements.md`](./requirements.md),
  [`entities.md`](./entities.md), [`data-models.md`](./data-models.md),
  [`api.md`](./api.md), and [`high-level-design.md`](./high-level-design.md).
  Requirement references below use the FR/NFR identifiers in `requirements.md`.

---

## Goal & non-goals

**Goal.** Give every Job a job-level water category, a dedicated iOS Daily
Humidity Readings with a complete history of editable dated entries in six fixed
reading groups, and a standalone current-data PDF that can be shared from Job
Detail.

**Non-goals.** Do not add a persisted humidity-readings/form row, custom reading
groups, notes, completeness state, audit/version history, offline behavior,
pagination, a combined export action, or Android-specific acceptance work. Do
not reorganize Rooms or Job-Level Items, and do not reproduce the physical paper
form's layout.

## Implementation overview

### Why this exists

Field users need to record changing environmental conditions over multiple days
and hand a complete record to an adjuster. Today a Job has no structured place
for those readings. This feature adds the record without turning the logical
form into another independently managed database entity.

### End-to-end flow

```text
Job Detail
  ├─ PUT /jobs/:jobId/water-category
  ├─ GET /jobs/:jobId/humidity-readings
  │    └─ daily_humidity_readings (newest first)
  │
  ├─ Daily Humidity Readings row ──> overview
  │    ├─ POST /jobs/:jobId/humidity-readings
  │    ├─ PUT /jobs/:jobId/humidity-readings/:readingId
  │    └─ DELETE /jobs/:jobId/humidity-readings/:readingId
  │
  └─ Share Humidity Readings
       └─ POST /jobs/:jobId/humidity-readings/pdf
            ├─ current Job + entries (oldest first)
            ├─ humidity readings HTML ──> Gotenberg ──> PDF
            ├─ deterministic R2 object ──> presigned URL
            └─ iOS download ──> native share sheet
```

### Existing behavior vs. proposed behavior

| Concern | Existing | After this feature |
|---|---|---|
| Job persistence | No water category or humidity readings | Nullable `jobs.water_category` plus Job-owned dated entry rows |
| Job Detail | Rooms, Job-Level Items, Details, and current exports | Water Category above Rooms, standalone Daily Humidity Readings row after Job-Level Items; no Forms header; Share Humidity Readings in Exports |
| Mobile navigation | No humidity readings routes | Overview, new-entry editor, and direct existing-entry editor |
| PDF generation | Demo sheet only | Separate humidity readings PDF generated from current persisted data on every share |

## Architecture decisions

Only decisions that constrain implementation are repeated here.

| # | Decision | Implementation consequence |
|---|---|---|
| **AD1** | The Daily Humidity Readings is logical, not a stored row. | Compose Job-owned entries in the service and API. Water category remains on the Job contract. Do not create `daily_humidity_readings_logs`. |
| **AD2** | Reading UUID is stable identity; date is editable and unique only within a Job. | Identify edits by `readingId`; enforce `UNIQUE (job_id, logged_date)`; never identify a reading by date. |
| **AD3** | Entry Save is a complete atomic replacement. | PUT carries the date and all six groups. An omitted reading clears its prior value; no merge or PATCH behavior. |
| **AD4** | Mobile strings are drafts; the API owns authoritative validation. | Convert nonblank strings to JSON numbers only on Save, then repeat date, shape, bounds, finiteness, and precision validation in Go. |
| **AD5** | One complete log response feeds Job Detail, overview, and editors. | Use `['jobs', jobId, 'humidity-readings']`; no per-entry GET and no pagination. |
| **AD6** | Humidity readings PDF generation is separate from demo-sheet generation. | Reuse renderer/object-store boundaries, but add a distinct service, handler, template/view model, route, and R2 key. Store no PDF metadata. |
| **AD7** | Four substantial commits are the approved history. | Backend CRUD, backend PDF, mobile CRUD, then mobile sharing. Tests land with each behavior; there is no tests-only cleanup commit. |

## Ordered implementation steps

Each step below is exactly one commit and must leave the repository buildable and
green. Generated sqlc files are committed with the source query that produced
them and are never edited by hand.

### Step 1 — Add the Daily Humidity Readings CRUD API end to end

**Outcome.** The database and authenticated API persist, read, replace, and
delete tenant-scoped humidity-readings data. Accessible Jobs return an empty logical
log before any entry exists (FR-1, FR-7–FR-19, FR-21,
FR-24, FR-36–FR-39; NFR-2–NFR-5, NFR-7).

**Depends on.** None.

**Files.**

- Create `db/migrations/000008_add_daily_moisture_log.up.sql` and the follow-up
  rename migration `000009_rename_daily_moisture_entries_to_daily_humidity_readings.up.sql`.
- Create the matching down migrations.
- Modify `db/queries/jobs.sql`.
- Create `db/queries/daily_humidity_readings.sql`.
- Regenerate `internal/store/models.go`, `internal/store/jobs.sql.go`, and create
  the generated `internal/store/daily_humidity_readings.sql.go` with
  `sqlc generate`.
- Create `internal/service/humidity_readings.go`.
- Create `internal/service/humidity_readings_test.go`.
- Create `internal/handler/humidity_readings.go`.
- Modify `cmd/api/main.go`.
- Modify `internal/integration/api_test.go` (the integration harness has its own
  route registry).
- Create `internal/integration/humidity_readings_test.go`.

**Changes.**

1. Add the exact Stage 3 schema:
   - nullable `jobs.water_category TEXT` constrained to `cat_1`, `cat_2`,
     `cat_3`, or `mold`;
   - `daily_humidity_readings(id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
     job_id UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE, logged_date
     DATE NOT NULL, readings JSONB NOT NULL, created_at TIMESTAMPTZ NOT NULL
     DEFAULT NOW(), updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW())`;
   - unique constraint `(job_id, logged_date)` and top-level JSON-object check.
   The down migration drops the child table before removing the Job constraint
   and column.
2. Add `UpdateJobWaterCategory` to `jobs.sql`. It must assign the nullable value
   directly—not use `COALESCE`—so JSON `null` clears the column, refresh
   `updated_at`, scope by both Job and tenant, and return the persisted category.
3. Add entry queries that keep tenant ownership in the SQL statement:
   - list the complete Job history newest-first;
   - insert with `INSERT ... SELECT` from a tenant-scoped Job so an inaccessible
     Job produces no returned row;
   - replace `logged_date`, the entire `readings` JSONB document, and
     `updated_at` only when entry ID, path Job ID, and owning Job tenant match;
   - delete only under that same entry/Job/tenant scope.
   Do not add `tenant_id` to the entry table or issue an unscoped child write
   after a separate authorization preflight.
4. Define transport-independent humidity-readings service results matching `api.md`:
   `DailyHumidityReadings` and `DailyHumidityReading`. Keep store
   models and `pgtype` values inside the service boundary. Encode dates as
   `YYYY-MM-DD`, timestamps as UTC RFC 3339 values through `time.Time`, blank
   summaries as `latest_logged_date: null`, and empty entries as `[]`, never
   `null`.
5. Give `HumidityReadingsService` a narrow `humidityReadingsStore` and an injected
   `func() time.Time` clock. Production passes `time.Now`; tests pass a fixed
   instant. Its public operations are `Get`, `CreateEntry`, `ReplaceEntry`, and
   `DeleteEntry`. `JobService` owns category validation and persistence.
6. Validate an entry request before calling a write query:
   - `logged_date` must parse exactly as `2006-01-02`;
   - `time_zone` must be a nonempty IANA name accepted by `time.LoadLocation`;
   - explicitly reject Go's special `Local` location name because it resolves
     the API server's configured zone rather than a requester-supplied IANA
     zone; `Local` is never a valid client timezone for this contract;
   - the date must be no later than `clock().In(location)`'s calendar date;
   - `readings` must contain exactly the six canonical object-valued group keys;
   - each group permits only `relative_humidity`, `temperature`, and `gpp`;
   - values must be JSON numbers, not strings or null;
   - ordinary decimal notation may have at most two fractional digits; exponent
     notation is rejected because it is not produced by the mobile draft and
     obscures the user-facing decimal-place rule;
   - RH is inclusive 0–100, GPP is at least 0, and temperature is any finite
     decimal, including negative.
   Decode numbers without `float64` coercion before precision validation. Once
   validated, persist one canonical six-group JSON document with empty objects
   retained and absent optional readings omitted.
7. Translate `pgx.ErrNoRows` from tenant-scoped Job or child operations into
   `ErrNotFound`. Translate SQLSTATE `23505` from create or replacement into a
   date-specific `ErrConflict`. All validation finishes before replacement so
   an invalid request cannot clear or partially update stored readings.
8. Add a strict `HumidityReadingsHandler` for entry operations and a job-owned
   category update on `JobHandler`. For every body-bearing operation use
   `json.Decoder.DisallowUnknownFields`, reject a second/trailing JSON value,
   and distinguish a missing `water_category` member from a present null value.
   Register:
   - `GET /api/v1/jobs/:jobId/humidity-readings`;
   - `PUT /api/v1/jobs/:jobId/water-category`;
   - `POST /api/v1/jobs/:jobId/humidity-readings`;
   - `PUT /api/v1/jobs/:jobId/humidity-readings/:readingId`;
   - `DELETE /api/v1/jobs/:jobId/humidity-readings/:readingId`.
   Use `mapServiceError` for the approved 400/404/409/500 model and the exact
   200/201/204 success statuses from `api.md`.
9. Register the same services, handlers, and five routes in both `cmd/api/main.go`
   and `internal/integration/api_test.go`. The production and integration route
   graphs must not diverge.
10. Add an integration request helper in `internal/integration/api_test.go` that
    accepts literal bytes and content type without JSON-marshalling them. Use it
    only for transport cases that the existing `interface{}` helpers cannot
    express: truncated JSON and two concatenated JSON values.

**Invariants and failure behavior.**

- GET first resolves the tenant-scoped Job, so an inaccessible Job is `404`
  rather than a misleading empty log. Category-only Jobs still return `200`.
- The service derives `latest_logged_date` from the same newest-first entry
  slice returned to the caller; no summary column can drift. Clients derive the
  entry count from `entries.length`.
- Date-only entries contain all six empty group objects and are valid.
- Create has no idempotency key. A repeated successful request conflicts on
  Job/date. Identical category and entry PUTs are idempotent.
- An entry ID under the wrong path Job and every cross-tenant operation return
  `404`; responses must not reveal whether the child exists elsewhere.
- Replacement changes the existing row in place. Its ID and `created_at` stay
  stable; `updated_at` advances; omitted readings are cleared.
- Job deletion cascades entries. There is no whole-log delete operation.
- No transaction is added: each category or entry mutation is one atomic SQL
  statement. Concurrent completed PUTs use last-successful-save-wins.

**Tests.** Add tests with this step, not after it.

Service tests call public service operations with a fake database boundary and
fixed clock; they do not call private validation helpers:

1. A fixed instant near a timezone boundary accepts the requester's current
   local date, accepts a past date, and rejects the next local day.
2. Invalid/missing timezone, the Go-specific `Local` timezone, and
   malformed/non-calendar dates return validation errors without invoking a
   write.
3. A date-only six-group document succeeds; whitespace/string/null values,
   missing/unknown groups, unknown readings, arrays, and non-object groups fail.
4. RH accepts 0 and 100 and rejects values outside; GPP accepts 0 and rejects
   negatives; temperature accepts negatives.
5. Integers, one decimal, and two decimals succeed; more than two decimals and
   exponent notation fail rather than round.
6. Store no-row and unique failures map to the public not-found/conflict errors;
   unexpected failures remain unexpected.

Authenticated integration tests exercise the HTTP interface against Postgres:

7. GET on a new Job returns the exact empty-log shape; category set and clear
   return canonical values and change only the category.
8. Missing/invalid category, unknown fields, malformed JSON, and trailing JSON
   are `400`; another tenant's Job is `404`.
   Entry requests using `time_zone: "Local"` are also `400`.
9. Create a date-only entry and a populated entry; GET returns complete entries
   newest-first with correct count/latest summary.
10. Duplicate create returns `409` and leaves one row. Replacing into another
    entry's date returns `409` and leaves the original readable through GET.
11. Replacement preserves ID/creation time, can correct the date, replaces all
    readings, and clears a formerly populated value when its key is omitted.
12. Invalid replacement is `400` and leaves the complete persisted entry
    unchanged through GET.
13. Wrong path Job, cross-tenant access, missing/deleted entry, and malformed
    UUID paths are `404` for replace/delete.
14. Delete returns `204`, refreshes the GET result, and a repeated delete is
    `404`.
15. Deleting the Job removes its entries through the foreign-key cascade.
16. An authenticated POST to another tenant's Job returns `404`; re-read the
    foreign Job through its owning tenant's GET and prove no entry was created.
    This case is separate from category, replace, and delete isolation because
    create uses its own `INSERT ... SELECT` authorization statement.

**Verification.** Before committing:

```bash
sqlc generate
gofmt -w internal/service/humidity_readings.go internal/service/humidity_readings_test.go internal/handler/humidity_readings.go internal/integration/humidity_readings_test.go
go test ./...
go vet ./...
make build
make test-integration
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.4 run
```

Run `sqlc generate` a second time and confirm it produces no additional diff.

**Commit message.** `Add daily humidity readings CRUD API`

---

### Step 2 — Add current-data humidity-readings PDF generation

**Outcome.** An authenticated caller can regenerate, store, and receive a fresh
download URL for a standalone humidity-readings PDF containing the complete current
history (FR-29–FR-37; NFR-2, NFR-5, NFR-7).

**Depends on.** Step 1.

**Files.**

- Create `internal/service/humidity_readings_pdf.go`.
- Create `internal/service/humidity_readings_pdf_template.go`.
- Create `internal/service/humidity_readings_pdf_test.go`.
- Create `internal/handler/humidity_readings_pdf.go`.
- Modify `internal/gotenberg/client.go`.
- Create `internal/gotenberg/client_test.go`.
- Modify `cmd/api/main.go`.
- Modify `internal/integration/api_test.go`.
- Create `internal/integration/humidity_readings_pdf_test.go`.

**Changes.**

1. Add a separate `HumidityReadingsPDFService`; do not add humidity-readings concepts to
   `PDFService` or `pdf_template.go`. Reuse the existing `ObjectStore` boundary
   and define a humidity-readings-specific renderer boundary with
   `RenderWithFooter(ctx, html, footerHTML string)`. Add that method to the
   existing Gotenberg client without changing `PDFRenderer.Render` or the demo
   sheet. Depend on the Step 1 store's tenant-scoped Job and complete
   newest-first entry query, plus an injected clock for deterministic
   `generated_at` and local generated-date formatting.
2. Implement `Generate(ctx, jobID, tenantID, timeZone)`:
   - validate UUIDs and the required IANA timezone;
   - load the tenant-scoped Job, mapping absence to `ErrNotFound`;
   - load the complete newest-first entry history and reverse a copy in memory
     to oldest-first before building presentation data;
   - return `ErrConflict` before rendering when no entry exists;
   - construct the humidity readings view model in canonical location/reading order;
   - render HTML, upload PDF bytes, presign the uploaded object, and return
     `{url, filename, generated_at}`.
3. Use deterministic object key
   `pdfs/<tenant-id>/<job-id>/humidity-readings.pdf`. Every generation overwrites the
   previous object only after rendering succeeds. Do not update
   `jobs.pdf_object_key`/`pdf_generated_at` and do not add humidity readings PDF metadata
   to PostgreSQL. A failed render/upload/presign returns an error and never
   reports a successful generation.
4. Build the response filename from the trimmed insured first/last name:
   normalize whitespace to hyphens, remove filesystem-unsafe characters, keep
   a bounded valid component, and append `-humidity-readings.pdf`. If the combined
   name contains no Unicode letter or digit, return
   `job-<first-8-job-id>-humidity-readings.pdf`. Keep the filename logic specific to
   the humidity readings export so image ZIP naming does not change.
5. Render a dedicated HTML document with:
   - insured name, property address, claim number, category, and the generated
     calendar date in the supplied timezone;
   - em dashes for missing Job fields and **Not specified** for null category;
   - one readable section per entry, oldest-first;
   - one six-row table per entry with columns Location, RH (%), Temperature
     (°F), and GPP;
   - canonical display labels and em dashes for absent readings;
   - print CSS that repeats table headers, avoids splitting a six-row entry when
     it fits on one page, and retains cell borders when a split is unavoidable.
   HTML-escape all Job-derived values through `html/template`.
   Build presence-aware display cells (for example, preformatted strings or a
   value-plus-present representation) so numeric zero never reaches the
   template as a falsey "missing" value. RH `0` and GPP `0` render as `0`; only
   an absent JSON key renders as `—`.
6. Build a separate minimal `footer.html` containing
   `Page <span class="pageNumber"></span> of <span class="totalPages"></span>`.
   Extend `internal/gotenberg.Client` with `RenderWithFooter` that submits both
   `index.html` and `footer.html` as `files` multipart parts to the existing
   Chromium conversion route. This is Gotenberg's supported page-number
   mechanism; do not use CSS Paged Media margin-box counters. Keep the existing
   one-file `Render` method and demo-sheet behavior unchanged, and share a small
   private multipart/render helper only if it makes the two public methods
   clearer.
7. Add a strict `HumidityReadingsPDFHandler` accepting only
   `{ "time_zone": "America/Denver" }`. Reject a missing field, unknown field,
   malformed body, or trailing JSON with `400`. Register
   `POST /api/v1/jobs/:jobId/humidity-readings/pdf` in production and integration
   route registries and return the API contract's `200` response.

**Invariants and failure behavior.**

- Each request reads current persisted data; there is no GET-latest endpoint,
  cached PDF shortcut, export-history row, or client-draft input.
- Mobile ordering and PDF ordering intentionally differ: the shared store query
  is newest-first; the PDF service reverses its bounded result to oldest-first.
- A category alone does not enable export. At least one persisted entry does;
  a date-only entry is sufficient.
- `generated_at` is the injected generation instant in UTC. Only its displayed
  calendar date is converted through the request timezone.
- Rendering or object-store failures are unexpected `500`s with no internal
  detail in the response. The old deterministic object may remain after a
  failure, but this failed request never returns its URL as a substitute.
- The PDF data path is unpaginated and never truncates entries.

**Tests.**

Service tests call `HumidityReadingsPDFService.Generate` and fake only database,
renderer, clock, and object-store boundaries:

1. Empty history returns conflict and never calls renderer or object storage.
2. Invalid timezone returns validation before storage; inaccessible Job returns
   not found.
3. A fixed UTC generation instant renders the expected local calendar date in
   two timezones while the response timestamp stays unchanged.
4. Captured renderer inputs have oldest-first dates, all six rows in canonical
   order, RH/°F/GPP headers, category labels, missing-value em dashes, escaped
   Job values, page-break CSS, and the exact Gotenberg page/total substitution
   classes in `footer.html`. The same fixture contains RH `0`, GPP `0`, and an
   actually absent reading; assert the zeroes render as `0` while only the
   absent cell renders `—`.
5. Filename uses a normal insured name and falls back to the first eight Job ID
   characters for blank or punctuation-only names.
6. The upload uses `application/pdf` and the deterministic tenant/Job key;
   presigning uses the existing short-lived PDF TTL.
7. Renderer, upload, and presign failures propagate and do not produce a result.

Gotenberg client tests use an `httptest.Server` boundary and assert that
`RenderWithFooter` sends a valid multipart request containing files named
`index.html` and `footer.html`, preserves both bodies, and handles non-200 and
malformed responses without changing the existing `Render` request.

Integration tests exercise the public endpoint with real Postgres, Gotenberg,
and MinIO:

8. Missing/invalid timezone and strict-body violations are `400`; another
   tenant's Job is `404`; a Job without entries is `409`.
9. A populated log returns URL, filename, and RFC 3339 generation time; the URL
   downloads a nonempty `%PDF` document stored at the deterministic key. A
   multi-page fixture is rendered and its extracted text contains numbered
   footers on the first and last page.
10. Generate once, replace a distinctive logged date and readings through the
    public API, then generate again. Assert the second captured renderer input
    and extracted PDF text contain the corrected date/readings and omit the
    superseded values. Byte inequality alone is not evidence of FR-29 because
    renderer metadata and generation timestamps can change stale output too.

**Verification.** Before committing:

```bash
gofmt -w internal/service/humidity_readings_pdf.go internal/service/humidity_readings_pdf_template.go internal/service/humidity_readings_pdf_test.go internal/handler/humidity_readings_pdf.go internal/integration/humidity_readings_pdf_test.go
go test ./...
go vet ./...
make build
make test-integration
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.4 run
```

For the multi-page fixture, save the downloaded integration PDF under `/tmp`
and use the already-available Poppler tools to confirm both page count and
rendered footer text:

```bash
pdfinfo /tmp/daily-humidity-readings.pdf
pdftotext -layout /tmp/daily-humidity-readings.pdf -
pdftoppm -png -r 144 /tmp/daily-humidity-readings.pdf /tmp/daily-humidity-readings-page
```

The output must show more than one page and `Page 1 of <total>` through
`Page <total> of <total>`. Read the rendered first page, every page on which an
entry crosses or approaches a page boundary, and the final page. Confirm table
headers repeat, location/value associations remain unambiguous, borders remain
visible, and six-row entry sections avoid splitting when they fit. Merely
finding counter markup in HTML, `%PDF` bytes, or extracted footer text does not
satisfy FR-34's readability requirement.

**Commit message.** `Add daily humidity readings PDF generation`

---

### Step 3 — Add the complete iOS humidity-readings CRUD workflow

**Outcome.** Job Detail exposes the logical log, and iOS users can review,
categorize, create, replace, and delete entries through dedicated screens with
truthful validation and dirty-state behavior (FR-2–FR-26, FR-36–FR-37; NFR-1–NFR-7).

**Depends on.** Step 1.

**Environment preflight.** Before changing code, source
`mobile/.env.development` and require a nonempty `SIMULATOR_UDID`. This ignored
worktree-local file currently may not contain one. If absent, inspect available
devices/runtimes outside the sandbox, reuse this worktree's dedicated simulator
when one exists, or create and boot a dedicated simulator with an installed iOS
runtime, then add its explicit UDID to `mobile/.env.development`. Confirm
`xcrun simctl bootstatus "$SIMULATOR_UDID" -b` and
`xcrun simctl listapps "$SIMULATOR_UDID"` address that exact device before
running `npm run ai-build`. Stop and report a blocker only if Xcode has no usable
iOS runtime; do not fall back to `booted` or another worktree's simulator.

**Files.**

- Create `mobile/lib/humidityReadings.ts`.
- Create `mobile/lib/humidityReadings.test.ts`.
- Create `mobile/lib/hooks/useHumidityReadings.ts`.
- Create `mobile/lib/hooks/useUpdateJobWaterCategory.ts`.
- Create `mobile/lib/hooks/useCreateHumidityReading.ts`.
- Create `mobile/lib/hooks/useUpdateHumidityReading.ts`.
- Create `mobile/lib/hooks/useDeleteHumidityReading.ts`.
- Modify `mobile/components/ui/date-input.tsx`.
- Create `mobile/components/WaterCategorySelector.tsx`.
- Create `mobile/components/HumidityReadingInput.tsx`.
- Create `mobile/components/HumidityReadingGroup.tsx`.
- Create `mobile/components/HumidityReadingForm.tsx`.
- Create `mobile/app/(app)/jobs/[id]/humidity-readings/index.tsx`.
- Create `mobile/app/(app)/jobs/[id]/humidity-readings/new.tsx`.
- Create `mobile/app/(app)/jobs/[id]/humidity-readings/[readingId].tsx`.
- Modify `mobile/app/(app)/jobs/[id]/index.tsx`.
- Modify `mobile/app/_layout.tsx`.
- Modify `mobile/app/(app)/_layout.tsx`.
- Create `mobile/maestro/daily-humidity-readings/crud.yaml`.
- Create `mobile/maestro/daily-humidity-readings/job-detail-state.yaml`.
- Create `mobile/maestro/daily-humidity-readings/overview-state.yaml`.
- Create `mobile/maestro/daily-humidity-readings/new-entry-state.yaml`.
- Create `mobile/maestro/daily-humidity-readings/edit-entry-state.yaml`.

**Changes.**

1. Define the complete mobile contract in `humidityReadings.ts`: location/
   reading literal unions; API log and entry types; canonical ordered metadata;
   a six-group string draft; empty-draft and persisted-entry conversion; and a
   `buildHumidityReadingRequest(draft, { now, timeZone, occupiedDates,
   currentReadingId })` result that either returns field errors or the exact
   complete API request. Do not put server state in Zustand. This builder is the
   sole client validation/conversion owner; React Hook Form tracks values and
   dirty state, then maps the builder's field errors into its public `setError`
   interface rather than defining a second Zod schema.
2. Reuse the existing `resolveDeviceTimeZone()` and
   `resolveCalendarDay(date, timeZone)` unchanged. Production passes
   `new Date()` plus the resolved zone to the request builder; tests inject both
   `now` and `timeZone` so UTC-boundary cases are deterministic. Do not add a
   second today/date-format implementation and do not use `toISOString()` for a
   calendar boundary.
3. Validate drafts before mutation:
   - date is required, parseable, and no later than device-local today;
   - an occupied date conflicts immediately (excluding the current entry's own
     ID/date while editing);
   - blank/whitespace values are omitted, never converted to zero;
   - normal decimal strings accept integers and one/two fractional digits;
   - more than two fractional digits, exponent text, nonnumbers, and nonfinite
     representations are errors;
   - RH/GPP/temperature bounds mirror the server.
   Preserve the exact user strings after validation failure; never round or
   rewrite the draft to match parsed numbers.
4. Add `useHumidityReadings(jobId)` at exact key
   `['jobs', jobId, 'humidity-readings']`. Add the three entry mutation hooks with
   the API paths from Stage 4. A job-owned category mutation updates only
   `water_category` in `['jobs', jobId]`. Successful entry
   create/replace/delete invalidates the exact log key. Mark humidity readings mutations with
   `meta: { handlesErrorLocally: true }`. Extend the root `MutationCache.onError`
   policy so `AuthError` is always handled first by the existing sign-out owner;
   only after that check may the metadata suppress the generic mutation Alert.
   Non-auth failures remain logged and are presented once by the humidity readings UI;
   all other mutations retain their current global behavior. This prevents the
   generic **Already added** line-item alert from owning humidity reading date conflicts
   without weakening session-expiry handling.
5. Extend `DateInput` with optional `maximumDate` and `clearable` props whose
   defaults preserve every existing caller. Apply `maximumDate` to both native
   pickers. When `clearable={false}`, remove the functional Clear action rather
   than rendering a focusable invisible control.
6. Implement `WaterCategorySelector` as one accessible dropdown select with five
   choices in this order: Not set, CAT 1, CAT 2, CAT 3, MOLD. The tapped selection is a
   pending display while its PUT runs; success adopts the server response;
   failure restores the cached persisted category. Disable repeat choices while
   saving so out-of-order responses cannot make an earlier tap win visually.
7. Implement `HumidityReadingInput` on a normal React Native text input—not
   `QuantityInput`, which is coupled to bottom sheets. Use the decimal keypad
   for RH and GPP, the native numbers-and-punctuation keyboard for temperature,
   an input accessory Done action on iOS, and a descriptive label including
   location and reading. Give accessory IDs stable field-specific values so
   eighteen inputs do not share one native ID.
8. Implement `HumidityReadingGroup` as the three labeled fields and
   `HumidityReadingForm` as the shared new/edit form. Render the six groups
   expanded in canonical order inside a full-screen ScrollView. The form is used
   by two dedicated routes: `new.tsx` for creating an entry and `[entryId].tsx`
   for editing an existing entry by stable ID. The form owns React Hook Form
   state, local validation, server error display, Save submission, busy-state
   protection, and the delete confirmation. It maps an `ApiError` 409 detail
   into the date/server error area, and maps other save failures to one
   plain-language retryable form error; it never shows the API client's
   method/path diagnostic to the user. Category and delete callers similarly
   own one context-specific Alert or inline message. The header Save action
   submits the form; a failed mutation leaves the screen and draft intact.
9. Guard screen removal whenever the React Hook Form draft is dirty. Use React
   Navigation's `usePreventRemove` hook to show exactly **Keep Editing** and
   **Discard Changes** when the user presses the back button or swipes back.
   Keep Editing cancels the navigation and preserves the draft. On successful
   save, reset dirty state from the returned entry before popping the route so
   no warning appears.
10. Build the overview route with complete newest-first date sections that
    expose all six reading rows and their RH/temperature/GPP values,
    loading/error/retry states, and an outlined **+ Add Entry** action above the
    date sections. Each date section has its own **Edit** button; tapping the
    reading table does nothing. Add Entry pushes `/new`, even when today is
    occupied; its draft defaults to today and immediately shows the occupied
    date error while allowing a past date. Edit pushes `/[entryId]` selected
    from the complete log cache by stable `entryId`; a missing entry after
    loading shows not found rather than silently constructing a new draft.
11. Add Delete Entry only in the edit route. Confirm with
    `Delete <readable date> entry?`; after the server confirms deletion, pop
    back to the overview. This applies even when the user edited fields before
    choosing Delete. A failed delete leaves the screen and draft active so the
    editor remains mounted and retryable.
12. Register all three routes in the app Stack. On Job Detail, render the
    job-owned Water Category selector above Rooms and insert one standalone
    tappable Daily Humidity Readings card after Job-Level Items and before Details.
    Do not add a Forms header. Render `0 entries` or
    `<n> entries · Latest <short date>` with singular `1 entry`. Humidity-readings-query
    loading must not hide already-loaded Job content; show a stable loading
    subtitle in the row and a retryable error state if needed.
13. Add one complete CRUD Maestro flow plus four state-specific flows using
    stable accessibility labels. Reuse `mobile/maestro/sign-in.yaml`; do not
    create another sign-in flow. `crud.yaml` exercises navigation, category
    set/clear, occupied-today feedback, date-only create, populated create with
    negative temperature, edit/full replacement/date correction, conflict
    preservation, dirty warning choices, delete cancel, and confirmed delete.
    Each `*-state.yaml` deterministically navigates to and stops on exactly the
    named screenshot state rather than relying on the final frame of the CRUD
    flow.
14. Capture each desired state by running the matching `*-state.yaml` flow and
    then `xcrun simctl io "$SIMULATOR_UDID" screenshot <path>`. Do not aim at
    `booted` or capture multiple filenames from one unchanged frame.

**Invariants and failure behavior.**

- Job Detail keeps existing Rooms and Job-Level Items behavior and does not gain
  a Forms heading.
- The editor always renders all six groups and eighteen reading inputs. It does
  not infer completeness, collapse empty groups, or autosave readings.
- Category state is independent from editor dirty state and persists
  immediately, including clear-to-null.
- A new editor with occupied today remains a new-entry editor; it does not route
  to today's existing entry or silently choose yesterday.
- The edit route uses stable entry ID. Correcting the date never changes route
  identity.
- A 409 or any failed save preserves all draft strings. A failed delete does not
  pop. Cached truth changes only after a successful response.
- Entry invalidation refreshes Job Detail summaries and overview history because
  both consume the same exact cache key.
- Temperature uses the native iOS numbers-and-punctuation keyboard so negative
  values can be entered. RH and GPP use the decimal keypad.
- Existing `DateInput` callers remain clearable and unbounded unless they opt
  into the new props.

**Tests.**

Pure Jest tests cover behavior through exported draft/date interfaces:

1. The request builder uses its injected instant and timezone to accept the
   local current date and reject the next local day on both sides of UTC
   midnight; the existing `resolveCalendarDay` tests remain the helper-level
   coverage.
2. Empty drafts retain all six groups; persisted values convert to strings
   without losing zero or negative values.
3. Blank/whitespace readings are omitted and date-only payloads remain valid.
4. Decimal, precision, RH, GPP, negative temperature, invalid text, and future
   date cases mirror Step 1's API rules.
5. Occupied-date validation rejects new and corrected dates but permits an
   existing entry to retain its own date.
6. Built requests always contain exactly six groups and the resolved IANA
   timezone.

Maestro verifies observable iOS behavior from the public UI as described in
Change 13. Capture and visually inspect explicit-UDID screenshots of:

7. Job Detail with the headerless Daily Humidity Readings row.
8. The overview with category choices and multiple newest-first rows.
9. The new-entry screen with six expanded groups and occupied-date feedback.
10. The existing-entry screen with populated readings and Delete Entry.

Manually exercise deterministic system-boundary failures on the simulator:

11. With a persisted category selected and the overview visible, stop this
    worktree's API before choosing another category. Verify one contextual
    failure message appears and the prior persisted category remains selected;
    restart the API and retry successfully.
12. With a persisted entry edit screen visible, stop this worktree's API before
    confirming Delete. Verify the editor and entry remain visible and retryable;
    restart the API and retry successfully. This validates FR-26/NFR-5 through
    the visible interface rather than a database back channel.
13. Modify an existing entry so the editor is dirty, then confirm Delete while
    the API is available. Verify the successful delete pops directly back to the
    overview without an unsaved-changes warning and the deleted date is absent.

**Verification.** Before committing:

```bash
cd mobile
set -a
source .env.development
set +a
test -n "$SIMULATOR_UDID"
xcrun simctl bootstatus "$SIMULATOR_UDID" -b
npm test -- --runInBand
npm run lint
npm run typecheck
npm run ai-build
```

With this worktree's API and Metro server running, first inspect whether the app
is already signed in. Run `make sign-in` only when it is signed out—the existing
flow deliberately assumes the Email field is visible. Then run the committed
flow against the explicit device from
`mobile/.env.development`:

```bash
cd mobile
set -a
source .env.development
set +a
maestro --device "$SIMULATOR_UDID" test maestro/daily-humidity-readings/crud.yaml
```

Capture each screenshot immediately after running its matching state flow.
Read all four distinct PNGs and compare them with the approved wireframe intent
and `docs/planning/mobile-interface-design.md`.

From the repository root, also run the Go CI lint gate before committing:

```bash
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.4 run
```

**Commit message.** `Add daily humidity readings iOS workflow`

---

### Step 4 — Add iOS humidity-readings PDF sharing

**Outcome.** Job Detail always exposes truthful humidity-readings-export availability and
can generate, download, and share the current PDF without overlapping another
iOS share sheet (FR-27–FR-35; NFR-1, NFR-2, NFR-5–NFR-7).

**Depends on.** Steps 2 and 3.

**Files.**

- Create `mobile/lib/hooks/useHumidityReadingsExport.ts`.
- Modify `mobile/app/(app)/jobs/[id]/index.tsx`.
- Modify `mobile/maestro/daily-humidity-readings/crud.yaml`.

No new native dependency is expected: reuse `expo-file-system` and
`expo-sharing` already used by `useDemoSheetExport`.

**Changes.**

1. Implement `useHumidityReadingsExport(jobId)` as a TanStack mutation with
   `meta: { handlesErrorLocally: true }`. Its mutation function POSTs the
   resolved device IANA timezone to
   `/jobs/:jobId/humidity-readings/pdf`, decode `url`, `filename`, and
   `generated_at`, delete any same-name cache file, download into `Paths.cache`
   using the server-provided filename, then invoke `Sharing.shareAsync` with PDF
   MIME type and UTI. Expose `share()` and the mutation's pending state as
   `isSharing`.
2. Preserve the root error policy: `AuthError` from token acquisition or a 401
   must reach the app-wide sign-out path even though this mutation handles other
   errors locally. The hook's local `onError` returns without showing an Alert
   for `AuthError`; for generation/download/share failures it logs and shows one
   plain-language actionable Alert. Do not invalidate humidity readings data: export is
   derived and writes no database state.
3. On Job Detail, render **Share Humidity Readings** beside the existing export cards
   on every accessible Job. When `entries.length === 0`, disable it and show exactly
   **Add an entry to enable export.** A category without an entry does not enable
   it. When enabled, pressing it calls the hook.
4. Expand the existing single-active-export guard so demo sheet, photos, and
   humidity readings PDF cannot start while any one is sharing. The actively running card
   retains its spinner; the other actions are disabled. Keep existing primary
   styling and photo visibility behavior unchanged.
5. Extend the Maestro flow to verify the disabled empty state, enabled state
   after a persisted date-only entry, export request progress, and presentation
   of the native iOS share sheet. Dismiss the sheet without sending the file.

**Invariants and failure behavior.**

- The card is discoverable while empty; unlike photo export, it is never hidden.
- Availability comes from the persisted log response, not local drafts or a
  remembered generated PDF.
- Every press regenerates through POST. Mobile never reuses a previously
  downloaded or presigned humidity readings PDF as the current artifact.
- The server-provided filename is authoritative for the local file and share
  sheet. The hook does not reconstruct it from Job data.
- A failed generation/download/share does not report success, alter the log
  cache, or leave the exports permanently disabled.
- Share-sheet mutual exclusion is local presentation state, not a server lock.

**Tests.** Through Maestro on the explicit iOS simulator:

1. Empty log shows the disabled card and required subtitle; tapping it does not
   start a request.
2. A date-only persisted entry enables the card.
3. Starting humidity readings share disables the other export cards and presents one
   native share sheet with the server filename.
4. Dismissing the share sheet restores every card's correct enabled state.
5. Force the PDF POST system boundary to return `401` with an expired/revoked
   test session and verify the app follows its existing session-expired sign-out
   path without also showing the humidity readings export Alert. This is a manual
   simulator check when Clerk session revocation is available; the implementation
   must not introduce a test-only auth path.

Capture and inspect the final Job Detail screenshot with all export actions and
the humidity readings card in its enabled state.

**Verification.** Before committing:

```bash
cd mobile
npm test -- --runInBand
npm run lint
npm run typecheck
npm run ai-build
```

Run the full Maestro flow with the explicit `SIMULATOR_UDID`, inspect the enabled
export screenshot, and run the repository-wide regression checks:

```bash
go test ./...
go vet ./...
make test-integration
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.4 run
```

**Commit message.** `Add daily humidity readings PDF sharing`

## Test strategy and traceability

Tests verify observable behavior through public service, HTTP, pure mobile
contract, and visible app interfaces. Database, clock, Gotenberg, R2, download,
and native sharing are system boundaries; tests may substitute those boundaries.
Do not mock service-to-handler, hook-to-component, or other internal
collaborators, and do not assert on private helpers or database state through a
back channel when GET exposes the result.

| Requirement area | Step | Verification interface |
|---|---:|---|
| Logical log, category, stable entry identity, CRUD | 1 | Public service operations and authenticated REST integration tests |
| Date, timezone, JSON shape, numeric bounds/precision | 1 and 3 | Server public operations plus exported mobile draft builder |
| Tenant isolation, uniqueness, atomic replacement, cascade | 1 | Authenticated REST and Postgres integration tests; state re-read through GET |
| Job Detail, overview, direct editor, dirty/delete flows | 3 | Jest for pure contract; Maestro for visible iOS behavior |
| Current-data PDF content, ordering, naming, failures | 2 | Public PDF service with boundary fakes; real HTTP/Gotenberg/MinIO integration |
| Export availability and native sharing | 4 | Maestro on explicit iOS simulator |
| Accessibility and visual fit | 3 and 4 | Stable labels, Maestro navigation, and explicit-UDID screenshot inspection |

## Failure semantics and edge cases

| Condition | Required handling |
|---|---|
| Job exists with no category or entries | GET `200` with null category, zero count, null latest date, and `[]`. |
| Category request is missing the member vs. explicitly null | Missing is `400`; null clears and returns `200`. |
| Today already has an entry | New editor still opens on today with immediate conflict guidance; draft remains editable. |
| Create or corrected date collides | API `409`; editor remains mounted with every draft string unchanged. |
| Future date around UTC midnight | Both tiers compare calendar dates in the supplied/resolved IANA timezone. |
| Blank input vs. zero | Blank key is omitted; numeric `0` is preserved and validated. |
| More than two decimal places | Reject without rounding or rewriting the draft. |
| Complete replacement omits an old reading | The old reading is cleared in the same atomic update. |
| Entry belongs to another Job/tenant | `404`; no existence disclosure and no write. |
| Category/save/delete fails | Present one context-specific error, do not navigate or mutate cached truth, retain the persisted selection or draft/entry, and allow retry. |
| Session expires during humidity readings mutation/export | Root `AuthError` owner signs out; local error ownership must not suppress it or stack a second Alert. |
| User leaves a dirty editor by back button or gesture | Block removal; offer only Keep Editing and Discard Changes. |
| Export has no entries | UI disabled; direct API request returns `409`. Category alone is insufficient. |
| PDF render/upload/presign fails | `500`, no success response, and no fallback to an older artifact. |
| Concurrent entry PUTs | Last successful response wins; no ETag, merge UI, or history. |
| Long history spans pages | Load every entry; repeat table headers and page numbering; do not truncate. |

## Verification summary

Run after every applicable step and once across the completed feature:

```bash
sqlc generate
go test ./...
go vet ./...
make build
make test-integration
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.4 run
cd mobile
npm test -- --runInBand
npm run lint
npm run typecheck
```

For Steps 3 and 4, also build and exercise this worktree's iOS app with
`make ai-dev`, `npm run ai-start`, `npm run ai-build`, the existing sign-in flow,
Maestro with the explicit simulator UDID, and explicit-UDID screenshots. The
implementation is not complete until the screenshots have been read and checked.

Before the final handoff, run the repository's required readability review once
over the complete nontrivial change. The plan-build orchestrator additionally
runs its per-step cold reviews, final integration review, and Stage 9 readability
review according to `metaplan.md`.

## Explicit assumptions

1. The approved commit history is the four steps above; a large step is kept
   together where migration, generated code, service, route, and integration
   tests form one coherent green behavior.
2. No new npm or Go dependency is needed. Existing React Hook Form, TanStack
   Query, Expo Router, native date picker, file system, sharing, Gotenberg, R2,
   and sqlc facilities are sufficient.
3. JSON exponent notation is not a mobile user input and is rejected so the
   two-decimal-place contract has one literal meaning at both tiers.
4. Typical logs remain bounded enough for one complete GET and one complete PDF
   read. Performance pagination work requires a new product decision.
5. The approved UI intent is the prior ASCII wireframe translated into the
   existing Reclaim design language; there is no separate pixel-perfect image
   reference for these new screens.
6. `mobile/.env.development` provides `RCT_METRO_PORT` but may not yet contain
   `SIMULATOR_UDID`. Step 3's mandatory environment preflight provisions or
   selects a dedicated device and records the explicit UDID before any iOS
   build or acceptance work. The existing sign-in flow and supplied test
   credentials remain valid for acceptance.
7. The pre-existing `.codex/config.toml` modification is unrelated. Planning
   may proceed, but Stage 8 must stop for the user's decision if the worktree is
   still dirty before implementation begins.

## Deferred / out of scope

- Dedicated `daily_humidity_readings_logs` persistence or a separate form lifecycle.
- Notes, attachments, custom locations/readings, completion state, approvals,
  authorship, history, optimistic concurrency, or audit records.
- Offline drafts, background sync, idempotency keys, or merge resolution.
- Pagination, filtering, CSV export, bulk import, or master Export All.
- Stored humidity-readings-PDF metadata, PDF history, or serving an earlier generation.
- Android-specific layout, keyboard affordances, Maestro acceptance, and
  screenshots.
- Refactors of existing demo-sheet or photo-export behavior beyond the small
  shared mutual-exclusion edit on Job Detail.

## Carried risks and open verification questions

- Gotenberg's `footer.html` page-number substitutions must be confirmed by
  extracting text from a rendered multi-page fixture in Step 2. The planned
  `RenderWithFooter` extension is the required renderer-boundary change; do not
  fall back to unsupported CSS page-margin counters or ship an unnumbered PDF.
- iOS may associate `InputAccessoryView` by native ID differently across
  eighteen inputs. Step 3's simulator run must verify that Done dismisses the
  focused input's keyboard.
- The approved Job Detail category choices are compact in ASCII but still require
  simulator inspection at the app's supported text sizes. Do not replace them
  with a sheet without routing that design change back through the user.

## Upstream impact

The Stage 7 critique forced one implementation-level clarification in
`high-level-design.md`: the existing Gotenberg client must gain a
humidity-readings-specific `RenderWithFooter` boundary because Chromium page numbering
uses a separate `footer.html`; unsupported CSS page-margin counters are not an
implementation option. This does not change the API or product behavior.

The plan otherwise implements the already approved Stage 3 replacement of a dedicated form table with
`jobs.water_category` plus Job-owned entries, the Stage 4 job-owned category PUT
and complete entry PUT, and the Stage 5 standalone Job Detail row without a
Forms header. The category placement is updated here ahead of Rooms; the other changes are reflected in `requirements.md`,
`entities.md`, `data-models.md`, `api.md`, and `high-level-design.md`.
