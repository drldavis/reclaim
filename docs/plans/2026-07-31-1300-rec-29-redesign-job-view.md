# REC-29 — Redesign Job View

- **Ticket:** [REC-29](https://linear.app/reclaimconstruction/issue/REC-29/redesign-job-view)
- **Branch:** `REC-29`
- **Created:** 2026-07-31 13:00

## Problem

`mobile/app/(app)/jobs/[id]/index.tsx` is a single `ScrollView` holding six
sections that accreted over time: Rooms, Job-Level Items, Job Details
(read-only), Insurance (read-only), Export, Delete. The reference design
(`mobile/designs/job-detail.png`) only ever covered the first two — everything
below was appended without a layout pass.

A real user repeatedly hit **Delete Job** after tapping an export button,
expecting a submit button there. Three causes compound:

**1. Visual weight is inverted.** Delete Job (`index.tsx:570-578`) is a
full-width filled `variant="destructive"` button — the most prominent button on
the screen. The export actions above it (`index.tsx:537-564`) are `size="sm"`
buttons in a wrap row. The rarest, most irreversible action is the largest
target; the routine one is the smallest.

**2. Generating the PDF reports nothing.** `useGenerateJobPdf`
(`mobile/lib/hooks/useGenerateJobPdf.ts`) only invalidates the job query on
success. The sole signal is the button relabeling `Generate PDF` → `Regenerate`
and a second `View / Share PDF` button appearing beside it. A user expecting
"submit" sees no confirmation and keeps scanning downward — where the next thing
is a big filled button.

**3. Export is a two-step workflow.** Generate, then share, with a state change
between them. The "I pressed the button, where is my PDF" mental model does not
survive it.

Compounding all three: the read-only Job Details and Insurance cards
(`index.tsx:455-518`, nine `FieldRow`s) duplicate the Edit screen verbatim on a
screen that already has an `Edit` button in its header, and they push export
roughly two screens below the fold.

## Decision

Four changes, derived from a four-way `design-an-interface` exercise. All four
independent designs moved delete off the scroll surface and fused
generate-then-share into one action; that convergence is the core of the fix.

**1. Delete Job moves to the bottom of the Edit screen.** It leaves job detail
entirely. This matches Contacts.app (destructive record operations live inside
the editing context) and the existing repo precedent of keeping destructive
actions off the content flow (`rooms/[roomId].tsx:193-205` puts Delete Room in
`headerRight`). Job detail's `headerRight` is already `Edit`, so the header is
not available here.

**2. Export becomes two tappable status rows, and one tap generates and
shares.** The `EXPORTS` section becomes a `ListCard` of rows that state what the
artifact is and when it was last produced. Tapping a row runs the whole export
and opens the native share sheet — the share sheet appearing *is* the success
signal, and the row's timestamp is a receipt that survives navigation. Four
buttons collapse to two rows.

**3. Job Details and Insurance collapse to expandable sections.** Collapsed by
default, showing a one-line summary; tapping expands the existing `FieldRow`s in
place. This reclaims the vertical space that pushed export below the fold while
keeping the adjuster's phone number one tap away.

**4. Export protocol moves into a `useJobExport` hook.** ~115 lines of
generate/presign/download/confirm/share/cleanup logic leaves the screen
component.

### Deliberate decisions

**The PDF is regenerated on every share.** `POST /jobs/:id/pdf` already returns
a fresh presigned URL (`internal/service/pdf.go:97`), so generate-and-share is
one request, not two — the old separate `GET /jobs/:id/pdf` existed only because
generate and share were separate user actions. Reusing the stored PDF would mean
silently shipping a sheet that predates the latest edits, and there is no
server-side signal for when a job's contents last changed (see *Out of scope*).
Cost: a Gotenberg round-trip on every share, including a second share to a
second recipient. Accepted — correctness over a few seconds on a once-per-job
action, and it deletes the entire generate/regenerate/view triad.

**Expand in place rather than navigate to `/edit`.** Two of the four designs
pushed the read-only sections into the Edit screen. Rejected: a field tech
calling the adjuster from the truck would land in a live form with real inputs
and an accidental-edit risk.

**No pinned footer action bar.** One design made export a permanently docked
bottom button, which fixes the misfire by making "the big button at the bottom"
always safe. Rejected: it taxes ~72pt of every field-tech visit for an action
that happens once per job.

**No descriptor/registry indirection for exports, and no status-dependent
layout.** Both were explored and rejected as over-built for two exports and one
delete — details in the conversation, not repeated here.

### Rejected

- *Move delete into a `⋯` overflow menu.* Hides Duplicate/Archive too, and
  replaces a labeled `Edit` text button with an extra tap on every edit.
- *Only move the delete button, leave export alone.* Stops this user deleting a
  job but leaves them unsure whether the export worked.

## Screen shape after the change

```
‹ Jobs            Rivera              Edit
──────────────────────────────────────────
Rivera, Maria                ( ● active ▾ )
──────────────────────────────────────────
ROOMS
┌ Kitchen            6 items           › ┐
└ Master Bath        5 items           › ┘
  ( + Add Room )

JOB-LEVEL ITEMS
┌ PPE – Suit Per Job #               4   ┐
└ Haul Debris – # Truck Loads        2   ┘
  ( + Add Job Items )

JOB DETAILS
┌ 2118 Oak St, Provo                   ⌄ ┐   ← collapsed
└────────────────────────────────────────┘

INSURANCE
┌ State Farm · Claim 44-1180           ⌄ ┐   ← collapsed
└────────────────────────────────────────┘

EXPORTS
┌ Demo Sheet PDF                         ┐
│   Last generated Jul 31, 2:14 PM     › │
├────────────────────────────────────────┤
│ Photos                                 │
│   23 photos · may take a few minutes › │
└────────────────────────────────────────┘

        (end of scroll — no red button)
```

## Implementation

### 1. New — `mobile/lib/hooks/useJobExport.ts`

Owns the entire export protocol. Move the following out of
`jobs/[id]/index.tsx` verbatim except where noted, preserving their existing
comments: `pendingExportMessage`, `confirmPendingExport`, `downloadPhotoExport`,
`refreshPendingPhotoCount`, `downloadConfirmedPhotoExport`, `sharePhotoExport`
(rename to `shareDownloadedPhotos`), `handleExportPhotos` (rename to
`sharePhotos`), `handleSharePdf` (rename to `sharePdf`).

```ts
export type JobExportArtifact = 'pdf' | 'photos';

export function useJobExport(jobId: string): {
  sharePdf: () => Promise<void>;
  sharePhotos: () => Promise<void>;
  busyArtifact: JobExportArtifact | null;
  photoCount: number;
  isPhotoExportSlow: boolean;   // photoCount >= 10
};
```

- Calls `useApiClient`, `useJobExportStatus(jobId)`, `useGenerateJobPdf(jobId)`
  internally; a single `useState<JobExportArtifact | null>` drives
  `busyArtifact`.
- `sharePdf` becomes one request: `const { url } = await
  generatePdf.mutateAsync()`, then download to
  `new File(Paths.cache, \`demo-sheet-${jobId}.pdf\`)` and `Sharing.shareAsync`.
  Drop the separate `api.get<JobPdf>(\`/jobs/${id}/pdf\`)` call. Keep the
  delete-if-exists guard before downloading.
- Both share functions keep their existing `try/catch/finally` shape: log via
  `logger.error`, `Alert.alert('Error', …)` on failure, clear `busyArtifact` in
  `finally`.
- Extract the `10` photo threshold to a named module constant.
- `photoCount` is `exportStatus.data?.photo_count ?? 0`.

`useGenerateJobPdf` and `useJobExportStatus` are unchanged. `JobPdf` may no
longer need to be imported by the screen.

### 2. New — `mobile/components/CollapsibleFieldSection.tsx`

Feature-level component (alongside `SelectItemSheet`/`LineItemSheet`), used
twice by job detail.

```ts
type CollapsibleFieldSectionProps = {
  title: string;                     // section heading, e.g. "Job Details"
  summary: string;                   // one-line preview shown when collapsed
  children: React.ReactNode;         // the FieldRow list
  defaultExpanded?: boolean;         // default false
};
```

- Renders the existing section-heading `Text` (`text-micro font-semibold
  text-hint uppercase tracking-widest mb-2`) above a `ListCard`.
- The `ListCard`'s first row is a `Pressable` toggling local `useState`
  expansion. Collapsed: shows `summary` (fall back to `"—"` when empty) and a
  chevron. Expanded: shows `children` below the header row, separated by
  `<Separator />`.
- Chevron: `Ionicons` `chevron-down` / `chevron-up`, `size={18}`,
  `color={colors.mutedForeground}` via `useTheme()` — matching the icon usage in
  `rooms/[roomId].tsx`.
- The toggle needs `accessibilityRole="button"`,
  `accessibilityState={{ expanded }}`, and `accessibilityLabel={title}` so
  Maestro and VoiceOver can target it. Do **not** wrap the expanded children in
  an `accessible` container (per `mobile/CLAUDE.md`).

### 3. `mobile/components/JobFormScreen.tsx`

Add an optional trailing slot so the edit route can append content below the
form without the create route changing:

```ts
footer?: React.ReactNode;   // rendered inside the ScrollView, below <JobForm/>
```

Render `{footer}` directly after `<JobForm … />`. No other changes; `new.tsx`
passes nothing and is untouched.

### 4. `mobile/app/(app)/jobs/[id]/edit.tsx`

Move the delete flow here from job detail.

- Add `useDeleteJob(id)` and `useJobLineItemSummary(id)` (only `totalLineItems`
  is needed, for the confirmation's stakes sentence).
- Port `handleDeleteJob` from `index.tsx:222-253` unchanged **except** the
  success navigation: `router.back()` would return to the deleted job's detail
  screen and 404. Use `router.replace('/')` to land on the jobs list. Keep the
  empty `catch` and its comment — the global mutation error handler surfaces the
  failure and we stay on the screen.
- Pass a `footer` to `JobFormScreen` containing a `Button variant="destructive"`
  labeled `Delete Job`, with `loading={deleteJob.isPending}`, separated from the
  form by top margin (`mt-10`) so it does not read as part of the form.

### 5. `mobile/app/(app)/jobs/[id]/index.tsx`

The bulk of the change.

**Remove:** `handleSharePdf`, `confirmPendingExport`, `downloadPhotoExport`,
`refreshPendingPhotoCount`, `downloadConfirmedPhotoExport`, `sharePhotoExport`,
`handleExportPhotos`, `pendingExportMessage`, `handleDeleteJob`, the
`isSharingPdf` / `isExportingPhotos` state, the `useDeleteJob` and
`useJobExportStatus` and `useGenerateJobPdf` calls, the entire `DELETE` block
(`index.tsx:567-578`), and every now-unused import (`Directory`, `File`, `Paths`,
`Sharing`, `ApiError`, `useApiClient`, `JobPdf`, `useGenerateJobPdf`,
`useDeleteJob`, `useJobExportStatus`, and `Button` if nothing else uses it —
`+ Add Room` and `+ Add Job Items` still do, so it stays).

**Keep unchanged:** the name + status pill row and its dropdown, ROOMS,
JOB-LEVEL ITEMS, both sheets, the loading/error branches, the header.

**Add:** `const { sharePdf, sharePhotos, busyArtifact, photoCount,
isPhotoExportSlow } = useJobExport(id);`

**JOB DETAILS / INSURANCE** — wrap the existing `FieldRow` lists in
`CollapsibleFieldSection`, keeping the rows and their `readOnly`/`last` props
exactly as they are. Summaries:

- Job Details: `job.property_address ?? ''`
- Insurance: `[job.insurance_company, job.claim_number && \`Claim
  ${job.claim_number}\`].filter(Boolean).join(' · ')`

**EXPORTS** — replace the button row with a `ListCard` of `ListItem`s. Keep the
`text-micro … uppercase` section heading.

- PDF row — always rendered. `title="Demo Sheet PDF"`. `subtitle` is
  `Last generated ${new Date(job.pdf_generated_at).toLocaleString()}` when
  `pdf_generated_at` is set, otherwise `"Not generated yet"`. `onPress={sharePdf}`.
- Photos row — rendered only when `photoCount > 0`, preceded by `<Separator />`.
  `title="Photos"`. `subtitle` is `${photoCount} photo${photoCount === 1 ? '' :
  's'}`, plus `' · may take a few minutes'` when `isPhotoExportSlow`.
  `onPress={sharePhotos}`.
- While `busyArtifact` is non-null, pass `trailing={<ActivityIndicator />}` on
  the running row and make both rows no-ops so a second export cannot start
  mid-flight (pass `onPress={undefined}`, which also drops `ListItem`'s chevron
  and reads correctly as unavailable).
- Drop the standalone "Last generated …" and "Exporting N photos …" paragraphs
  (`index.tsx:525-536`) — both are now row subtitles.

### 6. `mobile/lib/hooks/useDeleteJob.ts` — added during implementation

Not in the original plan; pulled in after implementation surfaced it. Deleting a
job fired `GET /jobs/<deleted-id>` (retried twice, all 404) because
`onSuccess` removed the job's cache entries while screens still mounted on that
job were displaying them — and a mounted screen whose data disappears from the
cache refetches it immediately. This predates the redesign (delete previously
ran from job detail, which had the same live query), but moving delete to
`/edit` widened it: the edit screen holds `useJobDetail` and
`useJobLineItemSummary`, and job detail stays mounted underneath with those plus
`useRoomView` and `useJobExportStatus`.

Fix: drop the `removeQueries` call entirely and make the list invalidation
`exact: true`. Nothing then asks for the deleted job, and its entries age out
via the 10-minute `gcTime`. Both halves are required — dropping the removal
while leaving the invalidation as a prefix match just moves the refetch to the
other call. Note `['jobs']` is exactly the list key (`useJobsList.ts:20`), so
`exact` loses no needed invalidation.

Known trade-off: the deleted job's stale detail data now lingers in cache for up
to `gcTime`. Reaching it requires deep-linking to a deleted job within that
window — the delete flow itself navigates to the jobs list via `replace`, so
there is no back-stack route to it.

## Revisions after design review

The first implementation landed as planned, and reviewing it on device showed
the plan had a vocabulary problem: rooms (navigate), the collapsed info
sections (expand), and the export rows (act) all rendered as a bordered card
with a chevron. On iOS a `›` chevron promises a pushed screen, which the export
rows do not do. Exports read as passive list items, and the collapsed sections
read as select controls — a bordered box containing only a value and a `⌄`.

Three changes supersede items 2 and 5 above.

**Export rows → `components/ExportActionCard.tsx`.** Each artifact is a
whole-card button with a verb-first title ("Share Demo Sheet", "Share 20
photos"). No chevron. The PDF card takes
`variant="primary"` (the screen's single amber fill, per `theme.md` usage rule
2, which job detail previously left unused); photos is outline. Labels do most
of the work here — "Demo Sheet PDF" is a noun and reads as something to open,
"Share Demo Sheet" is a command.

`subtitle` is optional and carries only what changes the user's next move — the
slow-photo-export warning. A "Last generated …" line was tried and removed: with
the sheet regenerated on every share it drives no decision, and because the
timestamp advances before the share sheet opens, it reads as "last sent" while
actually meaning "last built", which is wrong for anyone who cancels the share.
The subtitle slot is where REC-30's staleness warning lands once there is a
signal worth reporting.

**Collapsible sections → labelled plain text lines.** `CollapsibleFieldSection`
was deleted. `DETAILS` is now an uncarded label/value list of the facts checked
on site (address, insured phone, date of loss, insurer · claim #, adjuster ·
phone), each row omitted when empty. Deliberately uncarded: on this screen a
card now means "tappable", and these are reference facts. The full field set
stays on the Edit screen rather than being mirrored read-only here.

The labels are not decoration. An unlabelled first pass rendered a job whose
only populated field was `property_address = "Utah"` as a section containing the
single word "Utah". Address and phone carry no self-describing shape, so a short
or odd value reads as a mystery string; the label column makes every row legible
regardless of how sparse or strange the data is.

**`Button` destructive variant → ghost by default.** Not a plan item; found
while resolving the amber question. `theme.md` usage rule 4 and the "Delete
button (default)" component token both specify a transparent background with a
red border and red text, filling red only on press, "to add friction against
accidental taps". `button.tsx` rendered `bg-destructive` at rest instead, so
Delete Job was a solid red block — the highest-contrast element on the old
screen. The `destructiveBorder` token existed and was never wired up. The
press-tracking plumbing was already there; only the rest-state classes changed.
The theme had prescribed the fix for this ticket's bug and the component ignored
it.

## Edge cases

- **Job with zero photos** — the Photos row is absent; the PDF row is the only
  export. Matches today's gating (`exportingPhotoCount > 0`).
- **PDF never generated** — the row still renders and is tappable; its subtitle
  reads "Not generated yet". This is the first-export path and must work.
- **Export tapped twice** — guarded by nulling `onPress` while `busyArtifact` is
  set.
- **Share sheet dismissed without sharing** — `Sharing.shareAsync` resolves
  normally; `busyArtifact` clears in `finally`. The zip is still deleted, and
  the PDF cache file is still overwritten on the next run. Unchanged behavior.
- **Photo uploads still pending** — the 409 → refresh count → confirm → retry
  with `?acknowledge_pending=true` flow is preserved intact inside the hook.
- **Delete from `/edit` while the form is dirty** — the confirmation alert is
  the gate; unsaved edits are discarded with the job. Acceptable.
- **Deep link straight to `/jobs/:id/edit`** — `router.replace('/')` after
  delete still lands somewhere valid, unlike `router.back()`.
- **Collapsed section with no data** — summary falls back to `"—"`; the section
  still expands to show empty `FieldRow`s, consistent with today's screen.

## Verification

No Jest in this app. Verify by screenshot and by driving the UI.

1. `npx expo lint` and `npx tsc --noEmit` clean.
2. Screenshot job detail per `mobile/CLAUDE.md` — explicit `SIMULATOR_UDID` from
   `mobile/.env.development`, and confirm the app is on this worktree's Metro
   port before trusting the capture. Check: no red button anywhere on the
   screen, both info sections collapsed, EXPORTS visible with far less scrolling
   than before.
3. Expand Job Details and Insurance; confirm the `FieldRow`s render as they did
   and the chevron flips.
4. Tap the Demo Sheet PDF row on a job with line items — spinner appears in the
   row, then the iOS share sheet opens with a PDF. Dismiss it; confirm the row's
   timestamp updated.
5. Tap the Photos row on a job with photos — confirm the archive downloads and
   the share sheet opens.
6. Navigate to Edit; confirm Delete Job sits below the form, and deleting lands
   on the jobs list rather than a 404'd detail screen.
7. `mobile/maestro/` — check whether any existing flow targets `"Export Photos"`,
   `"Generate PDF"`, `"View / Share PDF"`, or `"Delete Job"` on job detail, and
   retarget it if so.

## Out of scope

Both are good follow-ups surfaced by the design exercise; neither is needed to
fix the misfire.

- **Combined PDF + photos export endpoint** (`GET
  /jobs/:id/export.zip?include_photos=`) so one share sheet covers both
  artifacts and the two rows become one.
- **Stale-PDF detection.** `jobs.updated_at` does not move when a `line_items`
  row or an image changes, so there is no signal for "the sheet predates the
  latest edits." Adding `content_updated_at` (touched on line-item and image
  writes) would let the PDF row warn "out of date" and would remove the need to
  regenerate on every share.
