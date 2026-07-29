# Metaplan — Export Images to Zip

- **Ticket**: [REC-10 — Export Images to Zip](https://linear.app/reclaimconstruction/issue/REC-10/export-images-to-zip)
- **Slug**: `export-images-zip`
- **Branch**: `REC-10`

## Ticket summary

Rooms accumulate photos, but there is no way to export them for an insurance
carrier. Add an export button that produces `<job-name>-images.zip` containing one
folder per room.

## Scope findings (from codebase survey)

- `images` table already stores `job_id`, `room_id`, `object_key`, `content_type`,
  `upload_status`; objects live in R2 under `images/<tenant>/<job>/<image>.<ext>`.
- Rooms are a JSONB array `[{id, name}]` on `jobs`; job-level photos use the
  `"job"` sentinel as `room_id`.
- Existing export precedent is the PDF flow: `POST /jobs/:id/pdf` renders → uploads
  to R2 → records `pdf_object_key`/`pdf_generated_at`; `GET /jobs/:id/pdf`
  re-presigns. Mobile downloads to cache and calls `Sharing.shareAsync`.
- `internal/objectstore.Client` has no download/`Get` method — server-side zipping
  requires adding one.

## Selected stages

- [x] **1 — Requirements** (`stage-requirements` → `requirements.md`) — **done**
      Naming/grouping rules and the zip-location decision are unspecified; the
      ticket is three sentences.
      *Outcome: server-side streamed zip (no migration, so stage 3 stays skipped);
      room-deletion cascade pulled into scope; upload limits split out as REC-25.*
- [x] **6 — Implementation plan** (`stage-implementation-plan` → `implementation-plan.md`) — **done**
      Touches backend service, a new objectstore method, a route, and mobile UI —
      worth an ordered plan.
      *Outcome: 10 ordered steps, 24 test cases. Export extends `ImageService`, split
      into `PrepareExport` (all logic, unit-testable) and `WriteExportZip` (thin I/O).
      Added an `export-status` endpoint so the zip route stays a pure byte stream.
      Cascade is non-transactional — ordering degrades into the handled orphan case.*
- [x] **7 — Plan critique** (`plan-critic` subagent) — **done**
      Cold-eyes pass on streaming/memory behavior and edge cases before code.
      *Outcome: 8 findings, all verified against source and all applied. Two were real
      design errors — mobile hardcoding the pending override (made FR-11 dead code) and
      `return nil` on mid-stream failure (client saw a clean 200 and shared a corrupt
      zip). Core architecture unchanged; see the plan's Revision history.*
- [x] **8a — Code + tests** (`codex-handoff` skill) — **done**
      The implementation. Codex asked 2 substantive questions, both of which exposed
      real errors in the plan (409 body unreachable on the client; `///` does not
      sanitize to empty). One review→fix cycle fixed 4 issues, including an FR-6 folder
      -collision bug that was also a hole in the plan. All verification green.
- [x] **8b — AI review** (`implementation-reviewer` subagent) — **done**
      Confirmed all counterintuitive mechanisms implemented faithfully. 2 findings:
      cached zips never deleted (fixed), and the room-dialog photo count (overruled —
      plan updated to match the code, see Step 9). Also noted a test that did not pin
      its decision (strengthened).
- [ ] **8b — AI review** (`implementation-reviewer` subagent)
      Verify the diff against the plan and requirements.

## Skipped stages

- **2 — Core entities** — no new domain entity; `images` and `jobs.rooms` already
  model everything the export reads.
- **3 — Data models** — **skipped, now settled.** Requirements chose a streamed zip
  over the PDF-style persist pattern, so nothing new is stored and there is no
  migration. This stage is no longer conditional.
- **4 — API** — a single endpoint whose shape reduces to one decision (stream vs
  generate-and-presign), which is being settled in requirements.
- **5 — High-level design** — one service + one handler + one screen change, all
  following the established PDF path.

## Decisions resolved in stage 1

All settled — see `requirements.md` for the reasoning.

1. **Server-side, in Go** — folder naming, orphan and pending rules live next to the
   rooms data; no native zip dependency on mobile.
2. **Streamed live**, not generate → store → presign. No migration, and no stale-zip
   risk after new photos are added.
3. **Naming** — `<First Last>-images.zip`; one folder per photo-bearing room;
   duplicate room names get `(2)`, `(3)`; photos are `<Folder>-NN.ext` in
   `created_at` order; unresolvable `room_id` (including the `"job"` sentinel) falls
   into an `Unassigned` catch-all.

## Scope changes from stage 1

- **Added:** room deletion must cascade to its photos and R2 objects, and the confirm
  dialog must state the photo count (FR-14/15). Destructive and irreversible — the
  part to watch most closely in review.
- **Added:** in-flight uploads warn with an export-anyway override rather than being
  silently dropped (FR-11/12).
- **Split out:** upload quotas and rate limiting became
  [REC-25](https://linear.app/reclaimconstruction/issue/REC-25/limit-image-uploads-to-bound-r2-storage-cost).
  An export-side cap was considered and rejected — it would not address the cost risk,
  which is R2 storage on the upload path.

## Railway proxy limits — resolved

Was the one open risk to the streaming decision. Now verified against
[Railway's published specs](https://docs.railway.com/networking/public-networking/specs-and-limits):
requests run up to **15 minutes while data keeps transferring**, and are closed after
**5 minutes with no data transferred**.

**The streaming design holds.** The idle timeout is irrelevant (the export never goes
quiet). The 15-minute cap is real and applies even mid-transfer, with no keep-alive or
resume available — but it is bounded by the *client's* connection speed, so it only
threatens large jobs on weak signal (~220 MB at 2 Mbps, ~560 MB at 5 Mbps, ~1.1 GB at
10 Mbps). A typical 30–60 photo job is comfortably inside it, and the failure is safe:
the proxy cut is indistinguishable from the deliberate abort, so the download rejects
rather than yielding a corrupt zip.

Note this is effectively a **platform-imposed cap on the export**, time-based rather
than size-based. It does not reverse the NFR-6 no-cap decision, but "no cap" is not
literally true in production. If it ever bites, the rejected persist pattern serves the
zip from R2 via a presigned URL, bypassing the proxy entirely.
