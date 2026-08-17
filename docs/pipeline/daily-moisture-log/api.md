# API Contract — Daily Moisture Log

## Protocol and representation

Extend the existing authenticated JSON REST API under `/api/v1`. The API exposes
a logical Daily Moisture Log composed from the Job's water category and its
Daily Moisture Entry rows; the resource does not imply a dedicated log table.

Canonical scalar values:

- Dates: `YYYY-MM-DD`
- Timestamps: RFC 3339 UTC strings
- Timezones: IANA names such as `America/Denver`
- Water category: `cat_1`, `cat_2`, `cat_3`, `mold`, or JSON `null`
- Readings: JSON numbers with at most two decimal places

Unknown request fields, trailing JSON values, missing required fields, JSON null
readings, and malformed representations are rejected.

## Shared response models

### DailyMoistureEntry

```json
{
  "id": "c4e2e86a-8022-42e3-b831-19c276597f55",
  "logged_date": "2026-08-14",
  "readings": {
    "affected_area": {
      "relative_humidity": 42.25,
      "temperature": 71.5,
      "gpp": 48
    },
    "unaffected_area": {},
    "outdoors": {},
    "dehumidifier_1": {},
    "dehumidifier_2": {},
    "ac_unit": {}
  },
  "created_at": "2026-08-14T18:00:00Z",
  "updated_at": "2026-08-14T18:00:00Z"
}
```

All six group objects are always present. Reading keys are present only when a
value exists.

### DailyMoistureLog

```json
{
  "job_id": "20826a0a-14c7-4364-bb20-612f1bf6eb8b",
  "water_category": "cat_1",
  "entry_count": 2,
  "latest_logged_date": "2026-08-14",
  "entries": []
}
```

`entries` contains complete DailyMoistureEntry values ordered newest-first.
When empty, `water_category` may still be set, `entry_count` is `0`,
`latest_logged_date` is `null`, and `entries` is `[]`.

## Operations

### Get the Daily Moisture Log

```http
GET /api/v1/jobs/:jobId/moisture-log
```

Purpose: supply the Job Detail summary, overview category, complete entry list,
and editor data through one cacheable representation.

Request body: none.

Success: `200 OK` with DailyMoistureLog. Every accessible Job returns a logical
log, including a Job with no category and no entries.

Errors:

- `404` if the Job does not exist in the authenticated tenant.

### Replace the Job water category

```http
PUT /api/v1/jobs/:jobId/water-category
```

Set request:

```json
{ "water_category": "cat_2" }
```

Clear request:

```json
{ "water_category": null }
```

`water_category` is required even though its value may be null. The operation
changes only this Job field and is called immediately when the user selects or
clears a category.

Success: `200 OK`:

```json
{ "water_category": "cat_2" }
```

The response always echoes the persisted canonical value. Repeating an
identical request is idempotent.

Errors:

- `400` for a missing or invalid category.
- `404` if the Job does not exist in the authenticated tenant.

### Create an entry

```http
POST /api/v1/jobs/:jobId/moisture-log/entries
```

Request:

```json
{
  "logged_date": "2026-08-14",
  "time_zone": "America/Denver",
  "readings": {
    "affected_area": {},
    "unaffected_area": {},
    "outdoors": {},
    "dehumidifier_1": {},
    "dehumidifier_2": {},
    "ac_unit": {}
  }
}
```

The complete six-group readings document is required. An all-empty document is
valid. `time_zone` validates that `logged_date` is not after the requester's
current local date; it is not persisted.

Success: `201 Created` with DailyMoistureEntry.

Errors:

- `400` for invalid date, timezone, readings shape, bounds, finiteness, or
  decimal precision.
- `404` if the Job does not exist in the authenticated tenant.
- `409` if the Job already has an entry on `logged_date`.

POST has no idempotency key. The unique Job/date rule prevents duplicate rows if
a client repeats a successful create.

### Replace an entry

```http
PUT /api/v1/jobs/:jobId/moisture-log/entries/:entryId
```

Request: the same complete `logged_date`, `time_zone`, and `readings` document
used by create.

The operation atomically replaces the entry date and every reading. Omitting a
previously saved reading clears it. Validation completes before persistence, so
an invalid replacement leaves the stored entry unchanged.

Success: `200 OK` with the complete persisted DailyMoistureEntry.

Errors:

- `400` for invalid date, timezone, readings shape, bounds, finiteness, or
  decimal precision.
- `404` if the Job or entry does not exist in the authenticated tenant, or the
  entry does not belong to the path Job.
- `409` if another entry for the Job already occupies `logged_date`.

Repeating an identical replacement is idempotent. There is no version or
precondition token; successful writes use last-successful-save-wins behavior.

### Delete an entry

```http
DELETE /api/v1/jobs/:jobId/moisture-log/entries/:entryId
```

Request body: none.

Success: `204 No Content`.

Errors:

- `404` if the Job or entry does not exist in the authenticated tenant, or the
  entry does not belong to the path Job.

Deleting an already deleted entry returns `404`; no idempotency guarantee is
added beyond the resulting absent state.

### Generate the moisture-log PDF

```http
POST /api/v1/jobs/:jobId/moisture-log/pdf
```

Request:

```json
{ "time_zone": "America/Denver" }
```

The timezone formats the generated calendar date. Each request reads current
persisted Job/category/entry data, regenerates the complete oldest-first PDF,
and returns a fresh short-lived download URL.

Success: `200 OK`:

```json
{
  "url": "https://presigned-download-url",
  "filename": "Jane-Smith-moisture-log.pdf",
  "generated_at": "2026-08-14T18:00:00Z"
}
```

`generated_at` is the generation instant in UTC; the PDF renders its calendar
date in `time_zone`.

Errors:

- `400` for an invalid or missing timezone.
- `404` if the Job does not exist in the authenticated tenant.
- `409` if the Job has no Daily Moisture Entries.

## Error model

Errors use the existing Echo JSON shape:

```json
{ "message": "an entry already exists for 2026-08-14" }
```

Status meanings:

- `400 Bad Request` — malformed JSON or semantic validation failure.
- `401 Unauthorized` — authentication middleware rejected the request.
- `404 Not Found` — tenant-scoped Job or child entry is inaccessible or absent.
- `409 Conflict` — a valid request conflicts with current state, including an
  occupied entry date or export of an empty log.
- `500 Internal Server Error` — unexpected failure with no internal detail
  exposed to the client.

The mobile client keeps the entry draft after any failed create or replacement.
A failed category PUT leaves the previously persisted category selected. A
failed delete leaves the entry visible.

## Cross-cutting behavior

### Authentication and authorization

All operations require the existing Clerk JWT middleware. Store queries scope
through the path Job's `tenant_id`; child entry operations verify both entry ID
and owning Job. Cross-tenant and mismatched parent access returns `404`.

### Pagination and ordering

No pagination is exposed for MVP. The logical log returns the complete history
newest-first. PDF generation uses the same complete history oldest-first.

### Concurrency and idempotency

- Category PUT and entry PUT are idempotent for identical payloads.
- Entry POST has no idempotency key; the unique Job/date constraint is the
  duplicate backstop.
- Entry writes have no version field or ETag and follow
  last-successful-save-wins.
- PDF POST intentionally regenerates on every request.

### Versioning

The operations are added beneath the existing `/api/v1` prefix. No new API
version is introduced.

## Explicit assumptions

- A logical resource may compose multiple storage models; API paths do not map
  one-to-one to database tables.
- The dedicated water-category PUT is clearer than patching the whole logical
  log or changing the existing general Job PATCH null semantics.
- Category changes persist immediately because the category is one independent
  field and does not share the entry editor's dirty state.
- The complete bounded entry history is small enough to return with readings in
  one response, avoiding a separate entry GET operation.
- Nested entry paths make Job ownership explicit and prevent an entry ID from
  being operated on without its parent context.
- PUT is appropriate for entries because the explicit Save action replaces the
  complete date-and-readings representation atomically.
- PDF generation follows the existing render/download/share contract and is
  never served from an earlier generation.

## Deferred

- Handler/service/store boundaries, query composition, transactions, cache
  invalidation, mobile route structure, and PDF storage mechanics are deferred
  to Stage 5.
- Exact implementation steps and verification commands are deferred to Stage 6.

## Upstream impact

Stage 4 resolved the final open requirements decision: selecting or clearing the
water category saves immediately. `requirements.md` and `data-models.md` were
updated to record that decision.
