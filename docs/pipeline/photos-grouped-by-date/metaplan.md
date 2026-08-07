# Metaplan — photos-grouped-by-date

**Ticket:** [REC-33 — Images separated by date](https://linear.app/reclaimconstruction/issue/REC-33/images-separated-by-date)
**Slug:** `photos-grouped-by-date`
**Branch:** `REC-33`

## Ticket

> In a room view, separate images by the date they were taken/uploaded.

## Scoping decisions (settled before stage 1)

- **Date source: upload date.** Group by the existing `created_at` on `images`, which is set at
  presign time. Capture date (EXIF `taken_at`) was considered and rejected for this ticket — it
  would need a new column, migration, API field, and EXIF extraction on both the camera and
  library paths.
- **Surfaces: room view + photo export.** The `PhotoGrid` on `jobs/[id]/rooms/[roomId]` and the
  exported photo ZIP built by `internal/service/image_export.go`. The PDF/demo-sheet export is
  out of scope.

## Known risk to resolve in requirements

The two surfaces compute "the date" in different places: the phone knows the device's local
timezone, the server has only a UTC `created_at`. Without a deliberate rule, a photo uploaded
late in the evening local time falls on the next day in the ZIP but the current day in the room
view. Requirements must pick the rule that keeps both surfaces agreeing.

**Resolved in stage 1** (R13–R15): the client sends its IANA zone as a query parameter on
`GET /jobs/:jobId/images.zip` and the server groups in that zone, falling back to UTC when the
parameter is absent or unparseable. Storage stays UTC.

## Selected stages

- [x] **1 — Requirements** (`stage-requirements`) — grouping granularity, header format, placement
      of the Add / uploading / failed tiles, export ZIP structure, and the timezone rule.
      → `requirements.md`. Settled: day granularity in device-local time; absolute `Aug 6, 2026`
      headers; groups newest-day-first with photos ascending inside; ZIP gains a
      `<Room>/<YYYY-MM-DD>/` level written oldest-first; the client passes its IANA zone to the
      export so both surfaces agree, falling back to UTC.
- [x] **6 — Implementation plan** (`stage-implementation-plan`) — two surfaces sharing one
      grouping rule; needs ordered steps and named files.
      → `implementation-plan.md`. 8 steps; the Go export work (step 6) is independent of the
      mobile work and can land in either order. Decided at plan time: `useRoomPhotos` returns
      only grouped output so the grid and viewer cannot disagree on order (AD1); `ts-jest` for
      `mobile/lib` pure functions, not wired into CI; `time/tzdata` embedded in the binary (AD6).
- [x] **7 — Plan critique** (`plan-critic` subagent) — cold read; mobile/backend consistency is
      exactly what fresh eyes catch.
      → Six findings, all verified against the code and all applied to `implementation-plan.md`:
      (1) the plan's "tests won't gate CI" claim was false — `ci.yml:57` already runs
      `npm test --if-present` — and bare `preset: 'ts-jest'` cannot work against
      `expo/tsconfig.base`; (2) the R8 test asserted an index into the wrong sequence and would
      have passed while proving nothing; (3) the screen and the export derived the timezone from
      two independent mechanisms, silently diverging when `Intl` degrades; (4) the Go
      `exportImage` helper cannot express a date and three existing subtests break, not one;
      (5) `createdAt` is a string, so within-day sorting needed numeric comparison;
      (6) verification omitted `npm run typecheck`, which CI runs.
- [x] **8a — Code + tests** (`codex-handoff`) — implementation.
      → All 8 plan steps implemented across 11 modified and 5 new files. Codex stopped with
      QUESTIONS on two sandbox blockers (a denied `GOCACHE` write, a stalled `npm install`), both
      cleared outside its sandbox rather than by resuming it. Two fixes applied during review:
      the Jest set was pinned to the 29 line (jest 30 cannot coexist with `react-native@0.81.5`,
      whose hoisted `jest-mock@29` breaks `jest-runtime@30`), and the R8 viewer-index test was
      changed to assert a literal index instead of deriving its expectation from the value under
      test. **Manual simulator verification is still outstanding.**
- [x] **8b — AI review** (`implementation-reviewer` subagent) — cold review of the diff against
      the plan and requirements.
      → Clean on structure: all 8 steps landed, R1–R21 met, both orderings preserved, AD1 verified
      by grep, the Denver evening case asserted at three layers. Four findings; three actioned:
      (1) **a regression this change introduces** — the viewer is index-addressed, and newest-first
      ordering means a confirming upload inserts ahead of older days, silently changing the photo
      on screen. Fixed by snapshotting the record list when the viewer opens, with deletes still
      shrinking the snapshot. (2) `Intl.DateTimeFormat` was constructed once per photo per render
      (~3,700 ICU calls during a 15-photo multi-select); now cached per timezone, and the group
      sort uses plain comparison on fixed-width ISO keys instead of `localeCompare`. (3) Nothing
      asserted the `tz`-absent default, so switching the handler to `time.Local` would have kept
      the suite green; added `absent` and `empty` rows. (4) `localDateKey` can throw on an Invalid
      Date — declined, no reachable input (`created_at` is `TIMESTAMPTZ NOT NULL`).

      **Second review pass** (cap reached) caught a regression in the viewer-snapshot fix itself:
      filtering the snapshot only *after* the delete request settled removed the optimistic hide,
      leaving the photo full-screen for a round trip that includes a synchronous object-storage
      delete — and a second tap in that window would 404 and alert on a delete that had actually
      succeeded. Also flagged `wasLast` being read from a pre-render snapshot, which two rapid
      deletes could use to leave the viewer open over zero photos. Both fixed by removing from the
      snapshot optimistically inside a functional updater, restoring it if the request fails.
      A third finding — the new Go test comment overclaimed, since CI runs `TZ=UTC` where
      `time.Local == time.UTC` — was fixed by correcting the comment to state the real limit.

## Skipped stages

- **2 — Core entities** — no new domain entity; grouping is a view concern over existing images.
- **3 — Data models** — no schema change; `created_at` already exists and is the chosen source.
- **4 — API** — the image JSON already returns `created_at`; at most one optional timezone
  parameter on the export, which requirements can settle.
- **5 — High-level design** — no new components or wiring; a pure grouping function plus a render
  change and an export path tweak.
