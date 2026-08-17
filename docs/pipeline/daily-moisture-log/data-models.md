# Data Models — Daily Moisture Log

## Persistence technology

Use the existing PostgreSQL database, golang-migrate migrations, raw SQL query
files, and sqlc-generated Go models. The feature extends `jobs` and adds one
child table; it does not introduce a dedicated Daily Moisture Log table.

## Data models

### Job extension

Add one nullable field to the existing `jobs` table:

| Field | Type | Nullability / default | Purpose |
|---|---|---|---|
| `water_category` | `TEXT` | nullable, default `NULL` | Optional Daily Moisture Log category |

Canonical stored values are lowercase machine values:

- `cat_1`
- `cat_2`
- `cat_3`
- `mold`

The UI and PDF map these to CAT 1, CAT 2, CAT 3, and MOLD. `NULL` maps to
**Not set** in the app and **Not specified** in the PDF.

The Job's existing `updated_at` is refreshed when the category changes. No
creator or category-specific audit fields are added because ownership and edit
history are out of scope.

### Daily Moisture Entry

Create `daily_moisture_entries`:

| Field | Type | Nullability / default | Key / purpose |
|---|---|---|---|
| `id` | `UUID` | non-null, `gen_random_uuid()` | Primary key and stable entry identity |
| `job_id` | `UUID` | non-null | Foreign key to `jobs(id)` with `ON DELETE CASCADE` |
| `logged_date` | `DATE` | non-null | Editable timezone-independent calendar date |
| `readings` | `JSONB` | non-null | Atomic fixed-group reading document |
| `created_at` | `TIMESTAMPTZ` | non-null, `NOW()` | Creation timestamp |
| `updated_at` | `TIMESTAMPTZ` | non-null, `NOW()` | Last successful replacement timestamp |

There is no `tenant_id` column. Every query scopes through the owning Job's
`tenant_id`, matching the existing `line_items` pattern and avoiding duplicated
tenant ownership that could become inconsistent.

There is no `created_by` column. All tenant users have the same permissions and
audit history is explicitly out of scope.

## Readings JSONB contract

`readings` always contains exactly these six object-valued group keys:

```json
{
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
}
```

Each group permits only these optional keys:

- `relative_humidity`
- `temperature`
- `gpp`

Rules:

- Values are JSON numbers, not strings.
- A blank reading is represented by an absent key.
- JSON `null` reading values are rejected.
- Empty group objects are retained, so date-only entries still have all six
  fixed groups.
- Unknown group or reading keys are rejected.
- Relative humidity is 0 through 100 inclusive.
- GPP is 0 or greater.
- Temperature is any finite number.
- Every number has at most two decimal places; excess precision is rejected and
  never rounded.

The service validates this complete contract before persistence. The database
adds a structural check that the top-level `readings` value is a JSON object.
Future-date validation remains service-level because it depends on request
timezone context.

## Relationships

- `jobs.water_category` realizes the logical Daily Moisture Log's optional
  category directly on its owning Job.
- `daily_moisture_entries.job_id` realizes Job ownership as a required
  many-to-one foreign key.
- A Job has zero or more Daily Moisture Entries.
- Deleting a Job cascades to every Daily Moisture Entry.
- The logical Daily Moisture Log returned to the application is composed from
  `jobs.water_category` plus the Job's ordered entry rows.

## Constraints and indexes

Proposed up migration:

```sql
ALTER TABLE jobs
  ADD COLUMN water_category TEXT;

ALTER TABLE jobs
  ADD CONSTRAINT jobs_water_category_check
    CHECK (
      water_category IS NULL
      OR water_category IN ('cat_1', 'cat_2', 'cat_3', 'mold')
    );

CREATE TABLE daily_moisture_entries (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id       UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
  logged_date  DATE NOT NULL,
  readings     JSONB NOT NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  CONSTRAINT daily_moisture_entries_job_date_unique
    UNIQUE (job_id, logged_date),

  CONSTRAINT daily_moisture_entries_readings_object_check
    CHECK (jsonb_typeof(readings) = 'object')
);
```

Proposed down migration:

```sql
DROP TABLE daily_moisture_entries;

ALTER TABLE jobs
  DROP CONSTRAINT jobs_water_category_check,
  DROP COLUMN water_category;
```

The unique constraint on `(job_id, logged_date)` enforces one entry per Job date
and supplies the ordered index needed for newest-first and oldest-first scans.
A second date index would be redundant. The entry UUID primary key supports
stable edit and delete operations when the date changes.

Entry count and most recent date are derived with aggregate queries. They are
not stored, preventing stale summary data after create, date correction, or
delete operations.

## Explicit assumptions

- Adding one form-specific nullable field to `jobs` is simpler than introducing
  a one-to-one table whose only independent value would be water category.
- The logical Daily Moisture Log remains a domain/UI concept without requiring a
  persistence record.
- `job_id` is the ownership and uniqueness boundary for entries.
- Entry UUID, not date, is the stable identity because date is editable.
- JSONB is appropriate because the six-group document is fixed, replaced
  atomically, and never queried by individual reading in current requirements.
- Object order in JSONB is irrelevant; mobile and PDF code define the canonical
  six-group display order.
- The entry list is bounded enough that no pagination-specific index is needed.
- PDF generation reads current Job and entry data and adds no PDF metadata
  columns or export-history table.

## Deferred

- Stage 4 resolved immediate category saving and the API resource, response,
  error, and timezone transport contracts in `api.md`.
- Query/service wiring and PDF transport/storage mechanics are deferred to
  Stages 5 and 6.

## Upstream impact

The Linear project originally prescribed a separate moisture-form record. The
user explicitly superseded that persistence choice during Stage 3: the Job now
stores `water_category`, entries belong directly to the Job, and the log is a
logical composition rather than its own table.

`requirements.md` and `entities.md` were updated to match. No observable product
behavior changed. Two formerly deferred lifecycle questions disappeared because
there is no form record to create or remove.
