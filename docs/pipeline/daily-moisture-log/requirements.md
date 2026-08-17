# Requirements — Daily Moisture Log

## Feature

Add an iOS Daily Moisture Log to every job, with an editable job-level water
category, dated environmental readings, and a standalone current-data PDF export.

## Goal / non-goals

### Goal

Give field users a reliable way to record, revise, review, delete, and share one
job's complete daily moisture history without changing the existing room and
job-level demolition workflows.

### Non-goals

- Reorganizing or replacing the existing Rooms and Job-Level Items navigation.
- Reproducing the wide physical paper form in the mobile UI or PDF.
- Notes, technician count, after-hours status, start time, or end time.
- Completeness indicators, draft/completed state, or approval workflows.
- Offline entry or queued synchronization.
- A combined master Export All action.
- Android-specific acceptance or visual verification for this feature.

## Requirements

### Functional requirements

#### Job-level form and navigation

- **FR-1:** Every job must expose one logical Daily Moisture Log composed from
  the Job's optional water category and its Daily Moisture Entries. The logical
  log does not require a dedicated persistence record.
- **FR-2:** Job Detail must retain its existing Rooms and Job-Level Items flows
  and add a standalone **Daily Moisture Log** row after Job-Level Items. The row
  must not have a **Forms** section header.
- **FR-3:** The Job Detail row must show `0 entries` when the log is empty. When
  populated, it must show the entry count and most recent logged date in the
  form `3 entries · Latest Aug 14, 2026`.
- **FR-4:** Tapping the Job Detail row must open a dedicated Daily Moisture Log
  overview rather than expanding or editing the log on Job Detail.

#### Overview and water category

- **FR-5:** The overview must show the water category, the complete entry
  history newest-first, and a consistent **Add Entry** action.
- **FR-6:** Entry rows on the overview must show only the readable logged date
  and a navigation chevron. They must not show a reading count, completeness
  hint, or status.
- **FR-7:** The form must support exactly these optional category values, in
  this order: **CAT 1**, **CAT 2**, **CAT 3**, and **MOLD**.
- **FR-8:** The category applies to the whole form, remains editable after
  entries exist, and can be cleared. The app must display **Not set** when it is
  blank.

#### Daily entries

- **FR-9:** Add Entry must open a new-entry editor whose date defaults to today
  in the device's current local timezone.
- **FR-10:** Past dates must be allowed and future dates must be rejected using
  the device's local calendar boundary. The client must supply its IANA timezone
  so the server can enforce the same boundary.
- **FR-11:** A form can have at most one entry for a calendar date.
- **FR-12:** If today already has an entry, Add Entry must still open a new
  editor defaulted to today, immediately explain that the date is already used,
  and allow the user to select a past date.
- **FR-13:** An existing entry's date can be changed unless another entry
  already occupies the destination date. A conflict must leave the user's
  draft intact so they can choose another date and retry.
- **FR-14:** A date-only entry with every reading blank is valid.
- **FR-15:** The entry editor must always show these six fixed reading groups,
  expanded and in this order:
  1. Affected Area
  2. Unaffected Area
  3. Outdoors
  4. Dehumidifier 1
  5. Dehumidifier 2
  6. AC Unit
- **FR-16:** Every group must contain exactly these optional readings:
  - Relative humidity (%)
  - Temperature (°F)
  - Grains per pound (GPP)
- **FR-17:** Blank or whitespace-only readings must remain absent and must not
  be converted to zero.
- **FR-18:** Readings must accept finite decimal values with at most two digits
  after the decimal separator. Values with greater precision must be rejected,
  not rounded.
- **FR-19:** Relative humidity must be from 0 through 100 inclusive. GPP must be
  0 or greater. Temperature may be any finite value, including a negative value.
- **FR-20:** Reading inputs must use a numeric keypad. Temperature inputs must
  provide an explicit minus-sign affordance on iOS.

#### Save, leave, and delete behavior

- **FR-21:** A daily entry must have one explicit Save action. Saving must
  validate and replace the complete entry atomically.
- **FR-22:** Attempting to leave an editor with unsaved changes must warn the
  user and offer **Keep Editing** and **Discard Changes**. Saving remains an
  action inside the editor and is not offered by this warning.
- **FR-23:** A failed save must preserve all entered values, explain the failure,
  and allow retry.
- **FR-24:** Concurrent edits use last-successful-save-wins behavior; the feature
  does not expose version history or merge controls.
- **FR-25:** Users must be able to delete an entry after a confirmation that
  names the readable date, for example **Delete Aug 14, 2026 entry?**
- **FR-26:** Successful deletion must return to the overview and refresh its
  entry list and Job Detail summary. Failed deletion must leave the entry
  available and allow retry.

#### PDF export

- **FR-27:** Job Detail must show a standalone **Share Moisture Log** action in
  Exports beside **Share Demo Sheet**.
- **FR-28:** Share Moisture Log must remain visible but disabled until at least
  one daily entry exists. While disabled, it must explain **Add an entry to
  enable export.**
- **FR-29:** Each share attempt must regenerate the PDF from the currently
  persisted form and entry data. A previously generated PDF must never be used
  as a substitute for current data.
- **FR-30:** The PDF must contain the complete history oldest-first, with no
  pagination or entry-count truncation at the data layer.
- **FR-31:** The PDF header must include insured name, property address, claim
  number, water category, and the generated calendar date in the requesting
  device's local timezone.
- **FR-32:** Missing insured name, property address, or claim number must render
  as an em dash (`—`). A blank category must render as **Not specified**.
- **FR-33:** Each logged date must render as a readable table with the six fixed
  locations as rows and RH, °F, and GPP as columns. A missing reading must render
  as an em dash (`—`).
- **FR-34:** The PDF must include page numbers and must remain readable across
  page breaks.
- **FR-35:** The shared filename must be
  `<insured-name>-moisture-log.pdf`. If the job has no usable insured name, it
  must be `job-<first-8-job-id>-moisture-log.pdf`.

#### Access and lifecycle

- **FR-36:** Every authenticated user in the job's tenant can view, create,
  edit, delete, and export that job's moisture-log data. No additional role or
  creator ownership restriction applies.
- **FR-37:** Tenant users must not be able to discover or access another
  tenant's moisture form or entries.
- **FR-38:** Deleting a job must delete its moisture form and all entries.
- **FR-39:** The feature must not provide a separate action to delete an entire
  moisture log.

### Non-functional requirements

- **NFR-1 — Supported target:** The feature's acceptance target is iOS. Visual
  and interaction verification must run against this worktree's explicitly
  configured iOS simulator and Metro port.
- **NFR-2 — Complete history:** The mobile overview and PDF generation must load
  the complete entry history for MVP; pagination is not required.
- **NFR-3 — Data integrity:** Date uniqueness, future-date rejection, numeric
  bounds, finite-number validation, and two-decimal precision must be enforced
  server-side even when the mobile client also validates them.
- **NFR-4 — Atomicity:** An entry save must never persist a partially updated set
  of readings.
- **NFR-5 — Failure truthfulness:** A failed save or delete must not make the UI
  appear to have accepted the operation.
- **NFR-6 — Accessibility:** New controls and reading fields must expose stable,
  descriptive accessibility labels suitable for VoiceOver and deterministic UI
  testing.
- **NFR-7 — Existing-system compatibility:** The feature must follow the current
  authenticated REST, tenant-scoped store, TanStack Query, Expo Router,
  Gotenberg, and R2 integration boundaries.

## Explicit assumptions

- Daily Moisture Log is a separate form, not a room and not a demolition
  Job-Level Item.
- Job Detail remains a hub; the overview and entry editor are separate views.
- The log is logically available for every Job and is not stored as a dedicated
  form record. Its water category belongs to the Job and its history comes from
  Daily Moisture Entry records.
- Water category is optional and is not required to save an entry.
- Date-only entries are intentional and valid because all readings are optional.
- Calendar dates are interpreted in the device's local timezone at the time of
  the operation; a saved date remains a date and does not shift with later
  timezone changes.
- The overview needs no derived reading count or completeness representation.
- An occupied default date is shown as a correctable validation state rather
  than changing Add Entry into an Edit action or silently choosing another date.
- Decimal precision beyond two places is rejected rather than rounded.
- No artificial value cap applies beyond RH's 100 maximum and the stated lower
  bounds; all accepted values must still be finite.
- The export action remains discoverable while unavailable.
- PDF generation uses persisted data, not an unsaved mobile draft.
- Typical remediation logs are bounded enough to load as one complete list for
  MVP.
- iOS behavior and appearance are the acceptance gate; Android-specific work is
  not required by this feature.

## Open questions

None. Stage 4 resolved that category selections and clears save immediately
through a dedicated idempotent water-category operation. A failed update retains
the previously persisted selection and reports the failure.

## Out of scope

- The paper form's other header fields, work-authorization flags, environmental
  sample sections, "What Happened?" area, and Daily Notes table.
- Notes or attachments on a daily entry.
- Custom reading groups, custom reading types, or multiple moisture forms per
  job.
- Entry status, completeness scoring, approvals, audit history, or edit history.
- Offline creation, offline conflict handling, or background synchronization.
- Bulk import, CSV export, or master Export All behavior.
- Android-specific design, validation, and screenshot acceptance.
