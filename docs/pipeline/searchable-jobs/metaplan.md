# Metaplan — searchable-jobs

**Ticket:** [REC-32 — Searchable jobs](https://linear.app/reclaimconstruction/issue/REC-32/searchable-jobs)
**Slug:** `searchable-jobs`
**Branch:** `dallinrldavis/rec-32-searchable-jobs`

> Make jobs searchable with a search bar at the top of the jobs list.

## Scope notes

Full-stack but small. Backend: a search filter on `ListJobsByTenant`
(`db/queries/jobs.sql` → `sqlc generate` → `internal/service/job.go` →
`internal/handler/job.go`). Mobile: a search input on `mobile/app/(app)/index.tsx`
plus a search term threaded through `mobile/lib/hooks/useJobsList.ts`. No new
entities, no migration required for the feature itself, no new endpoint.

**Finding that shaped the stage selection:** `mobile/app/(app)/index.tsx:103`
destructures only `{ jobs, isLoading, error }` from `useJobsList`. The hook is an
infinite query with `PAGE_SIZE = 20` and exposes `fetchNextPage`/`hasNextPage`, but
the screen never calls them and renders inside a plain `ScrollView` with no
end-reached handler — so the list shows at most the 20 most recent jobs today.
Client-side filtering would therefore only ever search the first page and would
silently fail to find older jobs. Search must be server-side. Whether to also fix
the pagination gap in this ticket is an open scope question for stage 6.

## Selected stages

- [x] **6 — Implementation plan** (`stage-implementation-plan`) — touches SQL, sqlc,
      service, handler, hook, and screen; worth an ordered plan. Also the place the
      skipped requirements decisions get settled (searchable fields, match
      semantics, debounce/empty-result behavior, whether search spans the
      ACTIVE/OTHER sections, pagination scope).
      → `implementation-plan.md`. Decisions D1–D8 recorded there; the pagination
      question this manifest left open is resolved as D6 (minimal `onScroll` fix).
- [x] **7 — Plan critique** (`plan-critic` subagent) — cheap isolated-context check
      before handing off to Codex.
      → Verified the plan's SQL claims empirically against sqlc v1.30.0 and Postgres
      17; both carried risks were disproven and removed. Seven second-tier findings,
      all applied to the plan: T7 literal ambiguity, missing page dedupe, scroll
      reset on term change, missing search+pagination test (T20), render branch
      precedence, the `Input` trailing-accessory slot (now Step 7, screen renumbered
      to Step 8), and two omissions (`edit.tsx:76` as a fourth `['jobs']` consumer,
      and the readability-review skill in Verification).
- [x] **8a — Code + tests** (`codex-handoff`) — the build.
      → Codex implemented all 8 steps in one pass with no QUESTIONS round trip.
      8 files modified, 2 test files added. `sqlc generate`, `go build`, `go vet`,
      `go test ./...`, the Docker integration suite, and `npx expo lint` all pass
      (integration suite independently re-run and confirmed, exit 0).
- [x] **8b — AI review** (`implementation-reviewer` subagent) — cheap
      post-implementation check against the plan.
      → Go layers clean: escape ordering, nil-not-empty, tenant scoping, and all
      of T1–T20 verified, including T7's backtick literals and T17's
      non-tautology. Two real mobile bugs found and fixed: (1) HIGH — the
      conditional wrapper in `Input` flipped the child element type from
      `TextInput` to `View` when the clear button appeared, destroying the native
      input and dropping focus after one keystroke; (2) MEDIUM — the `ScrollView`
      lacked `keyboardShouldPersistTaps`, so the first tap on a search result was
      swallowed by the keyboard. Also fixed: whitespace-only terms now trimmed at
      debounce commit so client and server agree on what counts as searching, and
      a comment pinning the order-dependent integration subtest.

**On-device verification: complete.** Built this worktree's `ios/` project, signed in,
seeded 30 jobs (27 active / 3 completed) directly into the worktree Postgres, and drove
the app with Maestro on `FD447DB3…`, confirmed loading this worktree's Metro (11407).

| Check | Result |
|---|---|
| Search bar pinned below header, survives scrolling 30 rows | Pass |
| Typing retains focus + keyboard (the HIGH bug) | Pass — all 5 chars of "smith" landed, cursor and amber focus border intact |
| Cross-field token match | Pass — "smith" returns Jane **Maple** via her address *4 Smith Ave* |
| Literal `%` (T17 on device) | Pass — "50%" returns only the `CLM-50%OFF` job, not all 30 |
| No-match state | Pass — "No jobs found / No jobs match …", distinct from "No jobs yet" |
| Clear button | Pass |
| First tap on a result with keyboard up (the MEDIUM bug) | Pass — navigated on the first tap |
| Pagination | Pass — `offset=20` request fired; `Filler22` (page 2 only) rendered |
| Delete during an active search (D8) | Pass — deleted job disappeared from the list |

Also confirmed from the API log: `search=50%25` is correctly URL-encoded, and the
debounce collapses keystrokes into one request per settled term.

**Readability review** (`.agents/skills/readability-review`, required by the repo-root
`CLAUDE.md`) ran at handoff. Two findings, both applied to
`mobile/app/(app)/index.tsx`:

- The list body was a five-branch nested ternary, which the skill explicitly rules
  against. Extracted to `renderListContent()` with explicit early returns, so the
  precedence (loading → error → empty → sections) reads top-down instead of having to
  be decoded.
- The `400` scroll threshold and `300` debounce were unexplained literals. Named
  `LOAD_MORE_THRESHOLD_PX` and `SEARCH_DEBOUNCE_MS` with comments stating what each
  controls.

Re-verified on device after the refactor: `"smith maple"` returns exactly the two
cross-field matches and excludes the single-token match, confirming D2 end to end.

Verification used a locally seeded fixture set of 30 jobs (27 active / 3 completed),
including two same-name records, a name/address pair that only matches across both
fields, and a claim number containing a literal `%`.

## Skipped stages

- **1 — Requirements** — skipped at the user's call; the feature is a single
  well-understood filter. Its open decisions move into the stage 6 converge loop.
- **2 — Core entities** — no new domain concepts; search is a filter over existing
  `jobs`.
- **3 — Data models** — no migration for the feature. The only storage question is
  whether to add an index (likely `pg_trgm`), which is one line in the
  implementation plan, not a stage.
- **4 — API** — one query param on an existing endpoint; the contract fits in a
  sentence in the plan.
- **5 — High-level design** — no new components or wiring; layering is already fixed
  by the codebase (handler → service → store).
