# REC-16 — 500 error when saving job level items

- **Ticket:** [REC-16](https://linear.app/reclaimconstruction/issue/REC-16/500-error-when-saving-job-level-items)
- **Branch:** `dallinrldavis/rec-16-500-error-when-saving-job-level-items`
- **Created:** 2026-07-20 14:25 · **Revised:** 2026-07-20 after review

## Root cause (confirmed from Railway prod logs)

```
"unhandled service error"
error: insert line item for job 2af295c6-…: ERROR: duplicate key value violates
       unique constraint "line_items_job_id_item_name_idx" (SQLSTATE 23505)
```

Two defects, with clearly separate ownership:

**1. The UI submits duplicate POSTs (the actual bug).**
The prod log shows six POSTs to one job inside a 160ms window — three 201s
(.022, .023, .038) and three 500s (.066, .068, .180): the same three item names
submitted twice concurrently. `SelectItemSheet.handleDone`
(`mobile/components/SelectItemSheet.tsx:58`) had no re-entry guard and its Done
button was never disabled, so a double-tap started two `confirmSelection` runs
(`mobile/lib/hooks/useRoomView.ts:108`) over the same cached snapshot. The
client-side dedup in `upsertLineItemValue` can't help — it reads a snapshot
neither run has invalidated yet.

**2. The API reported a client error as a server fault.**
`line_items` has a unique index on `(job_id, item_name)`. Nothing in `internal/`
inspected Postgres error codes, so `23505` fell through `mapServiceError`'s
`default` branch (`internal/handler/job.go:156-162`) and became a 500.

## Decision: fix the client, correct the status code — do not make POST idempotent

An earlier revision of this plan made the insert an `ON CONFLICT … DO UPDATE`
upsert. **That was rejected on review**, correctly:

- The server was behaving properly by rejecting a duplicate insert. The client
  was at fault.
- An upsert makes the client defect *invisible*: if the guard regresses later,
  duplicate POSTs silently succeed and nobody finds out. That trades a visible
  bug for a hidden one.
- It changes POST semantics (201 asserting creation when nothing was created)
  to compensate for a UI bug.

What remains genuinely a backend defect is only the **status code**: 500 means
"the server malfunctioned," which is untrue here and pollutes on-call signal.
A client-caused constraint violation is a 409.

## Changes

**1. Guard the confirm sheet** — `mobile/components/SelectItemSheet.tsx`
`isSubmittingRef` short-circuits re-entry synchronously (before any re-render);
`isSubmitting` state drives the Done button's `disabled` prop for feedback. The
flag clears in `finally`, so a failed confirm doesn't wedge the sheet, and the
existing `logger.error` + `onClose()` behaviour is preserved.

**2. Map `23505` → 409** — `internal/service/errors.go`, `internal/service/line_item.go`
`isUniqueViolation` tests for SQLSTATE 23505 via `errors.As` on
`*pgconn.PgError`. `CreateLineItem` translates it into `ErrConflict` with a
diagnostic message; the raw constraint name never leaves the service layer.

**3. User-facing message** — `internal/handler/line_item.go`
The handler owns HTTP presentation, so the user-facing wording lives there:
`"<item name>" is already on this job`. The item is named deliberately — the
client posts several items in parallel, so "one of them already exists" isn't
actionable.

**4. Show the message instead of the log string** — `mobile/lib/api.ts`, `mobile/app/_layout.tsx`
`ApiError` now exposes `detail` (the API's own message). The global mutation
handler shows `Already added` + that message for a 409, instead of the
`POST /path failed (409): …` form built for logs.

**5. Test** — `internal/integration/api_test.go`
A duplicate POST returns **409**, the body names the item, and the message
leaks neither `23505` nor the constraint name. Also asserts the rejected POST
left the existing row untouched (its `item_data` unchanged, no merged key).

## Verification

- `go vet ./...`, `go test ./...`, integration suite (Docker) — all pass.
- `npx expo lint` — exit 0.
- **Driven in the simulator.** Reproduced the genuine stale-cache case: loaded
  the job, inserted a conflicting row directly in Postgres (simulating another
  device), then added the same item in the app. Result: alert reading
  `Already added` / `"Haul Debris - # Truck Loads" is already on this job`.
  Postgres confirmed the existing row kept its value (`count: "2"`) and no
  duplicate row was created.

## Known gap

The in-flight disabled state of the Done button was **not** visually verified —
against a localhost API the mutation completes in ~10ms, too fast to capture.
The `disabled` wiring is confirmed by code (`Button.tsx:38,81`), not by pixels.

## Follow-ups (not in this ticket)

- **`PUT /jobs/:id/line-items/{item_name}`.** `item_name` is a client-known
  natural key, so the idempotent verb is PUT. That removes the race by contract
  rather than by database trick, and is the right long-term shape. Breaking
  contract change: route table, handler, and both mobile call sites.
- **Worktree-scoped API log.** `/tmp/reclaim-api.log` is shared across all
  worktrees and `make dev`/`ai-dev` pipes through `tee`, which truncates. A
  concurrent worktree wiped the log mid-verification here.
