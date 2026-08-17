# Core Entities — Daily Moisture Log

## Entities

### Job

The existing aggregate that owns the Daily Moisture Log and supplies the insured
and property information used by the PDF.

Key conceptual attributes relevant to this feature:

- Stable job identity
- Owning tenant
- Insured name
- Property address
- Claim number
- One logical Daily Moisture Log

### Daily Moisture Log

The single logical job-level form that groups the optional water category and
complete daily-entry history. It is composed from attributes on the Job and its
Daily Moisture Entry children rather than persisted as a dedicated form record.

Key conceptual attributes:

- Owning job
- Optional water category: CAT 1, CAT 2, CAT 3, or MOLD
- Collection of dated Daily Moisture Entries
- Derived entry count
- Derived most recent logged date

The log has no separate user-facing identity; users identify it through its job.

### Daily Moisture Entry

One day's environmental readings within a Daily Moisture Log. An entry has a
stable internal identity so correcting its date does not replace its identity.

Key conceptual attributes:

- Stable internal identity
- Owning Daily Moisture Log
- Editable calendar date
- Fixed set of six Location Readings values

The date is unique within the owning log but is not the entry's identity.

## Value objects

### Location Readings

The optional numeric readings for one fixed measurement location within an
entry. This is a value object, not an independently addressable entity.

Attributes:

- Optional relative humidity
- Optional temperature
- Optional grains per pound

Each entry always has values for these six fixed locations, in order:

1. Affected Area
2. Unaffected Area
3. Outdoors
4. Dehumidifier 1
5. Dehumidifier 2
6. AC Unit

Blank readings are represented as absent values inside the location value, not
as separate records and not as zeros.

### Water Category

An optional enum-like value belonging to the Daily Moisture Log. It is not a
separate entity because it has no identity, lifecycle, or attributes of its own.

Allowed values:

- CAT 1
- CAT 2
- CAT 3
- MOLD

## Derived output

### Moisture Log PDF

The standalone PDF is derived from the current Job, Daily Moisture Log, and
Daily Moisture Entries each time it is shared. It is not a domain entity, has no
independent lifecycle, and does not create a history of export records.

## Relationships

- A **Tenant** has many Jobs through the existing system relationship.
- A **Job** owns exactly one logical Daily Moisture Log.
- A **Daily Moisture Log** belongs to exactly one Job.
- A **Daily Moisture Log** owns zero or more Daily Moisture Entries.
- A **Daily Moisture Entry** belongs to exactly one Daily Moisture Log.
- A **Daily Moisture Entry** contains exactly six fixed Location Readings value
  objects.
- Deleting a Job removes its Daily Moisture Log and every Daily Moisture Entry.
- Access to the log and entries is inherited from the owning Job's tenant.

## Explicit assumptions

- The logical Job-to-log relationship is one-to-one even though there is no
  dedicated log record.
- The owning Job is the log's domain identity and stores the water category.
- A Daily Moisture Entry needs an immutable internal identity because its date is
  editable.
- Date uniqueness is a rule within one log, not a global rule.
- The fixed locations and their three readings are values within an entry, not
  independently addressable entities.
- Entry count and most recent logged date are derived summaries, not separate
  entities.
- Water Category is a constrained value on the log.
- PDF generation is derived behavior rather than a persistent business record.
- No creator ownership is modeled for logs or entries; authorization follows the
  existing tenant-to-Job relationship.

## Deferred to data-model stage

- How the logical log is realized across the Job and entry storage models.
- Entry table, key, foreign-key, cascade, timestamp, and tenant-scoping shapes.
- Concrete date and decimal representations.
- The JSON representation and keys for the six Location Readings values.
- How absent readings are encoded.
- How the unique-within-log date rule is enforced.
- Whether derived summaries are queried, computed, or stored.

Category-save behavior remains deliberately deferred to Stage 4 as recorded in
`requirements.md`. Stage 3 resolved that there is no empty-form persistence
lifecycle because there is no dedicated form record.

## Requirements impact

Stage 3 later clarified, with user approval, that Daily Moisture Log remains a
logical domain entity but is not persisted in its own table. The Job stores its
water category and owns the entry rows directly. `requirements.md` was updated
to match.
