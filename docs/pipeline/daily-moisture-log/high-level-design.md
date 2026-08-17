# High-Level Design — Daily Moisture Log

## System shape

```text
Job Detail / Overview / Entry Editor
  -> TanStack Query hooks
    -> authenticated REST handlers
      -> MoistureLogService
        -> tenant-scoped sqlc queries
          -> jobs + daily_moisture_entries

Job Detail Share Moisture Log
  -> MoisturePDFService
    -> current Job + entries
    -> HTML template -> Gotenberg -> R2 -> presigned URL
```

## Backend components

### Store queries

Add sqlc queries dedicated to Daily Moisture Log behavior:

- Update one tenant-scoped Job water category, including explicit null.
- List a tenant-scoped Job's entries newest-first.
- Insert an entry only for a Job visible to the tenant.
- Replace an entry only when its ID, path Job, and tenant all match.
- Delete an entry only when its ID, path Job, and tenant all match.
- Reuse the complete newest-first entry query for PDF generation and reverse the
  bounded result in memory before rendering. This avoids a second ordering-only
  store operation whose semantics could drift.

Ownership checks belong in the SQL statement whenever the operation can express
them atomically. This avoids a tenant preflight followed by an unscoped write.
The generated `*store.Queries` satisfies narrow service-owned interfaces rather
than becoming the services' public vocabulary.

### MoistureLogService

`MoistureLogService` owns the logical form's application behavior:

- Compose Job water category and newest-first entries into the API overview.
- Validate and replace water category.
- Validate entry dates against an injected clock and request timezone.
- Validate the exact six-group JSON document, reading keys, finite values,
  bounds, and two-decimal precision.
- Create and atomically replace complete entries.
- Delete tenant- and Job-scoped entries.
- Translate PostgreSQL uniqueness failures into `ErrConflict`.
- Return service result types rather than leaking generated store models to the
  handlers.

The service depends on a narrow `moistureLogStore` interface. Time is a system
boundary: production uses the real clock and tests inject a deterministic one.
Validation parses JSON numbers without first coercing them to floating-point
form so decimal precision can be checked before canonical persistence.

### MoistureLogHandler

`MoistureLogHandler` owns the JSON operations:

- GET logical overview.
- PUT Job water category.
- POST entry.
- PUT complete entry replacement.
- DELETE entry.

It extracts tenant and path identifiers, rejects unknown fields and trailing
JSON, and maps typed service errors through the existing `mapServiceError` path.
It does not contain domain validation or SQL knowledge.

### MoisturePDFService

The moisture PDF remains separate from the existing demo-sheet `PDFService`:

- Load the current tenant-scoped Job and complete entry history, then reverse it
  to oldest-first for presentation.
- Reject an empty entry history.
- Map stored machine values into the PDF's readable labels and missing-value
  representation.
- Build a moisture-specific template view model.
- Render through the existing Gotenberg client with a moisture-specific
  `RenderWithFooter` boundary that sends both `index.html` and Gotenberg's
  supported `footer.html`. The footer uses Chromium's `pageNumber` and
  `totalPages` substitution classes; CSS page-margin counters are not relied on.
- Upload to a deterministic tenant/Job moisture-log object key in R2.
- Return a fresh presigned URL, filename, and generation timestamp.

The service reuses the renderer and object-store abstractions, not the demo
sheet's data model or template. It writes no PDF metadata to PostgreSQL and
overwrites the prior moisture PDF object on each successful generation.

### MoisturePDFHandler

A small handler owns only the timezone-bearing PDF generation request and its
response. Keeping it separate prevents the JSON CRUD handler from acquiring
Gotenberg and R2 responsibilities.

## Mobile components

### Domain contract and validation

`mobile/lib/moistureLog.ts` defines the mobile-side API types, category and
location metadata, empty six-group values, readable labels, draft conversion,
and client validation. Reading drafts remain strings while the user types;
validated nonblank drafts become JSON numbers only when Save constructs the
complete request.

The Go and TypeScript sides each define their own constants because they cannot
share runtime code. Contract and integration tests pin both sides to the API
artifact.

### Query and mutation hooks

- `useMoistureLog(jobId)` reads and caches the complete logical overview at
  `['jobs', jobId, 'moisture-log']`.
- `useUpdateWaterCategory(jobId)` performs the immediate dedicated PUT.
- `useCreateMoistureEntry(jobId)` creates one complete entry.
- `useUpdateMoistureEntry(jobId, entryId)` replaces one complete entry.
- `useDeleteMoistureEntry(jobId, entryId)` deletes one entry.
- `useMoistureLogExport(jobId)` generates, downloads, and shares the current PDF.

On successful category PUT, the hook updates `water_category` in the exact
moisture-log cache. Entry mutations invalidate that exact key so Job Detail,
overview, editors, and export availability converge on the server result. Failed
mutations do not replace cached truth or discard the editor draft.

Moisture mutations mark themselves as locally presented. The root mutation-error
policy still handles `AuthError` first and signs out; only non-auth errors skip
the generic app-wide Alert and receive one feature-specific inline message or
Alert. This prevents duplicate or line-item-specific error copy without bypassing
the established session owner.

### Routes and screens

```text
/jobs/[id]/moisture-log             overview
/jobs/[id]/moisture-log/new         new-entry editor
/jobs/[id]/moisture-log/[entryId]   existing-entry editor
```

Job Detail adds a standalone Daily Moisture Log row immediately after
Job-Level Items. It has no Forms section header. The row uses the moisture-log
query for `0 entries` or the count/latest-date subtitle.

The overview owns:

- Inline Radio choices for Not set, CAT 1, CAT 2, CAT 3, and MOLD.
- Immediate category persistence with rollback to the saved value on failure.
- Newest-first date-only entry rows.
- The Add Entry action.

The existing-entry route is a direct editor rather than a read-only detail
screen. Both editor routes use the same feature-level `MoistureEntryForm` and
associated reading components. Only the existing-entry screen exposes Delete
Entry.

### Form components

Feature-level components keep the screen routes focused on loading, mutation,
and navigation:

- `MoistureEntryForm` owns the date field, six expanded groups, Save integration,
  validation presentation, and dirty state.
- `MoistureReadingGroup` renders the three reading fields for one fixed location.
- `MoistureReadingInput` provides numeric-keypad behavior and the temperature
  minus-sign affordance.
- `WaterCategorySelector` renders the inline five-choice Radio group and saving
  state.

The existing `DateInput` gains optional maximum-date and non-clearable behavior
so an entry date cannot be cleared or selected beyond device-local today without
changing existing callers' behavior.

React Navigation's removal guard covers header back, gesture back, and other
navigation while the React Hook Form draft is dirty. Saving successfully resets
dirty state before navigating back. Save failure leaves the form mounted and
unchanged.

Confirmed deletion also disarms the removal guard before navigating, including
when the user edited the draft before choosing Delete. A failed deletion leaves
the guard and draft active.

### Export integration

Job Detail always renders Share Moisture Log next to Share Demo Sheet. It uses
the shared moisture-log entry count to disable the action and show the required
subtitle while empty. The export hook supplies device timezone, downloads the
returned URL to the provided filename in cache, and invokes the native share
sheet. Demo sheet, moisture PDF, and photo export actions share the existing
single-active-share guard because iOS cannot present overlapping share sheets.

## Wiring and data flow

### Load and navigate

1. Job Detail requests Job data and the logical moisture log.
2. The moisture service loads the tenant-scoped Job and its complete entries.
3. Job Detail renders the standalone row and export state.
4. The overview reuses the same cache key rather than issuing a parallel data
   shape.
5. Tapping a date routes by stable entry ID; the editor selects the complete
   entry from the cached history.

### Update category

1. The selector sends the selected canonical value or null immediately.
2. The handler and service validate and tenant-scope the Job update.
3. The successful canonical response updates the cached logical log.
4. Failure leaves the last persisted selection visible and reports the error.

### Create or replace an entry

1. The editor validates local string drafts and builds the complete API document.
2. The service repeats all authoritative validation using request timezone.
3. One SQL statement inserts or replaces the entire entry.
4. A unique date violation returns a conflict without changing the draft.
5. Success resets dirty state, invalidates the logical-log cache, and returns to
   the overview.

### Delete an entry

1. The existing-entry screen confirms with the readable date.
2. One tenant- and parent-scoped SQL statement deletes the entry.
3. Success invalidates the logical-log cache and returns to the overview.
4. Failure leaves the entry screen and cached entry intact.

### Generate and share PDF

1. Job Detail supplies the current device timezone to the PDF endpoint.
2. The PDF service reads current persisted Job/category/entry data.
3. The service renders a moisture-specific HTML document, uploads the resulting
   bytes to R2, and presigns the deterministic object.
4. Mobile downloads the returned URL to the returned filename and presents the
   iOS share sheet.

## Cross-cutting concerns

### Authentication and tenant isolation

Existing Clerk middleware supplies tenant identity. All store operations scope
through the owning Job. Entry update and delete operations verify the entry's
path Job and tenant in the write statement. Inaccessible and mismatched
resources remain indistinguishable as `404`.

### Validation and failure handling

Mobile validation gives immediate field feedback; the service is authoritative.
Database checks and uniqueness remain final integrity backstops. Expected
validation, not-found, and conflict failures use typed service errors. Unexpected
failures continue through centralized structured logging and a detail-free 500.

### Transactions and concurrency

Category and entry mutations each change one row in one statement, so they need
no explicit transaction. Entry replacement is atomic because the date and JSONB
document update together. No locks, versions, or ETags are added; completed
writes are last-successful-save-wins.

The logical overview and PDF are read compositions. Their bounded sequential
reads are accepted without a long-lived transaction; each query sees committed
data, and no requirement promises a historical snapshot across a concurrent
edit.

### Accessibility and iOS verification

Every new input and action has a stable accessibility label. Noninteractive
wrappers must not collapse their child accessibility trees. Maestro uses those
labels for CRUD, error, dirty-navigation, and delete flows. Screenshots use the
explicit simulator UDID and are visually inspected against the approved
wireframe intent and existing design language.

## Key decisions and tradeoffs

- **Logical API over storage-shaped API:** the mobile caller consumes one
  moisture-log concept while PostgreSQL keeps the simpler Job column plus child
  table.
- **Dedicated category PUT:** clearer and safer than a misleading logical-log
  PATCH or changing the general Job PATCH null contract.
- **Immediate inline category choices:** a single independent value does not
  justify form dirty state or another modal; Not set makes clearing explicit.
- **Full entry replacement:** matches explicit Save, makes clearing unambiguous,
  and keeps partial-update merging out of both client and server.
- **Direct edit route:** avoids a redundant read-only screen and extra Edit tap.
- **Complete history query:** simplifies caching and direct editor hydration;
  accepted because MVP history is bounded and pagination is out of scope.
- **Separate moisture PDF service:** reuses infrastructure without coupling two
  distinct document models and templates.
- **Deterministic R2 object:** avoids unbounded generated-file accumulation and
  follows the existing demo-sheet pattern; the latest generation overwrites the
  preceding object.
- **No explicit read transaction:** avoids infrastructure complexity for a
  product contract that requires current committed data but not point-in-time
  snapshot isolation across concurrent edits.

## Explicit assumptions

- The Job Detail standalone row appears after Job-Level Items and before Details,
  with no Forms header.
- Inline Radio choices fit the overview and are preferable to another sheet or
  action menu.
- The existing complete-history bound remains appropriate for mobile caching.
- The editor owns a string draft and never writes partial readings as the user
  types.
- New feature components live outside `components/ui`; they compose existing
  primitives rather than expanding the generic design system unnecessarily.
- Existing auth, error mapping, Gotenberg, R2, native sharing, and query-client
  providers remain the integration boundaries.

## Verification architecture

- Public MoistureLogService operations receive store and clock boundary fakes;
  tests assert returned behavior rather than private helpers.
- Authenticated integration tests use PostgreSQL for migrations, constraints,
  tenant isolation, API shapes, CRUD, date correction, cascade deletion, and
  conflicts.
- PDF service tests cover labels, ordering, missing values, category mapping,
  zero-versus-absence rendering, filenames, page-safe markup, and footer input;
  Gotenberg client tests verify the two-file multipart contract; the existing
  integration environment verifies real rendering, page-number text, and R2
  download.
- Mobile unit tests cover pure draft validation/conversion and date handling.
- Maestro verifies visible behavior through the signed-in iOS app. Separate
  state flows navigate and stop before each explicit-UDID screenshot so Job
  Detail, overview, new entry, and existing entry are four distinct captures.
- Simulator failure injection at the API boundary verifies category rollback,
  failed-delete retry, and preservation of the root session-expiry owner.

## Deferred / upstream impact

Exact file edits, commit boundaries, test cases, commands, and screenshot states
are deferred to Stage 6.

Stage 5 changed one upstream navigation requirement with user approval:
`requirements.md` now specifies a standalone Daily Moisture Log row after
Job-Level Items and explicitly removes the Forms section header. No data-model
or API change resulted.

Stage 7 clarified the renderer boundary after repository inspection showed that
Chromium does not implement CSS page-margin counters. The moisture service uses
Gotenberg's supported separate `footer.html` input through a new
`RenderWithFooter` method, while the existing demo-sheet `Render` behavior stays
unchanged. This is an implementation correction required by FR-34, not a product
or API contract change.
