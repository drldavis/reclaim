# Metaplan — Daily Moisture Log

- **Ticket**: [Daily Moisture Log project](https://linear.app/reclaimconstruction/project/daily-moisture-log-ab905ed39a1c/overview)
- **Slug**: `daily-moisture-log`
- **Branch**: `main`

## Ticket summary

Add one lazily persisted Daily Moisture Log to every job. The form has an
optional job-level water category, dated entries containing six fixed reading
groups, mobile create/edit/delete flows, and its own current-data PDF export.
Existing Rooms and Job-Level Items navigation remains available.

## Scope findings

- This is a cross-stack feature spanning PostgreSQL migrations and sqlc queries,
  Go handler/service/store layers, Expo Router screens and TanStack Query hooks,
  and the existing Gotenberg/R2 PDF pipeline.
- The project extends Job persistence with a water category and adds child daily
  entries with a per-Job/date uniqueness rule. The Daily Moisture Log itself is
  logical and has no dedicated row.
- The existing Job Detail screen has separate Rooms, Job-Level Items, Details,
  and Exports sections that the moisture-log navigation and share action must
  extend without reorganizing the existing flows.
- The physical reference is already stored at `docs/images/daily_log.jpeg`; it is
  a domain reference only, not a mobile or PDF layout specification.
- The deleted REC-34 issue is not part of the contract. The Linear project
  description is the sole ticket reference.

## Selected stages

- [x] **1 — Requirements** — **done.** Settled the standalone log navigation,
      overview and editor behavior, date and numeric validation, destructive and
      unsaved-change flows, iOS acceptance target, and current-data PDF contract.
      Deferred three category/form persistence-lifecycle choices to stage 4 as
      explicitly requested.
- [x] **2 — Core entities** — **done.** Modeled one logical log per Job, stable
      child-entry identity distinct from editable date, fixed Location Readings
      value objects, Water Category as a constrained value, and PDF as derived
      output rather than a domain entity.
- [x] **3 — Data models** — **done.** Added nullable `jobs.water_category` and a
      direct `daily_moisture_entries` child table with stable UUID identity,
      per-Job/date uniqueness, cascade deletion, and validated fixed-group JSONB.
      Explicitly replaced the project's proposed one-to-one form table with the
      simpler user-approved Job composition.
- [x] **4 — API** — **done.** Defined a composed logical-log GET, dedicated
      immediate `PUT /jobs/:jobId/water-category`, atomic entry create/replace/
      delete operations, timezone-aware validation, conflict semantics, and a
      current-data PDF generation response.
- [x] **5 — High-level design** — **done.** Separated logical-log CRUD from the
      moisture PDF pipeline, defined tenant-scoped store/service/handler wiring,
      shared mobile form components and cache behavior, direct edit routing,
      immediate inline category selection, and the headerless standalone Job
      Detail row approved through ASCII wireframes.
- [x] **6 — Implementation plan** — **done.** Settled four substantial green
      commits: the CRUD API, current-data PDF API, complete iOS CRUD workflow,
      and iOS PDF sharing. The executable plan names exact files, invariants,
      requirement-derived tests, commands, edge cases, and commit messages.
- [x] **7 — Plan critique** — **done.** A cold Claude `plan-critic` pass found
      six material plan defects, which were corrected. Claude's required fresh
      verification pass could not run because its configured Opus API balance
      was exhausted. With explicit user authorization, fresh context-free Codex
      critics reviewed the revision, found ten further concrete defects across
      two passes, and every finding was incorporated without changing the four
      approved commit boundaries.
- [x] **Linear issue creation** — **done after Stage 7 settled, as required.**
      Created REC-35 through REC-38 from the four reviewed implementation steps
      and linked their dependency order.
- [ ] **8 — Build loop** — implement, verify, cold-review, approve, and commit
      one plan step at a time.
- [ ] **8f — Integration review** — cold-review the complete feature from its
      recorded base after the final plan-step commit.
- [ ] **9 — Readability review** — cold-review the new API, service, hook, and UI
      interfaces across the complete feature.

## Skipped stages

None. The new persistence model, API surface, mobile workflows, and standalone
PDF export make every planning and review stage material.

## Pipeline amendments

- Linear implementation issues must be created after stage 7, once the cold plan
  critique has settled and the implementation plan is stable. Issue boundaries
  must not be invented before then. Issue creation occurs at the stage 7
  checkpoint before stage 8 begins.
- The user explicitly authorized fresh Codex subagents as the Stage 7 fallback
  after Claude's first successful critique and the later Opus credit failure.
  This is a review-provider amendment only; the cold, read-only scope and
  findings contract were preserved.

## Build ledger

- **Feature base**: `766d56c32c6291192375a45e4a2fc2053b2b61c5`

The feature base was recorded immediately before Stage 8 began, after the
working-tree gate was resolved. Each row below is one approved commit and one
Linear implementation issue.

| Step | Outcome | Linear issue | Status | Commit |
|---:|---|---|:---:|---|
| 1 | Add the Daily Moisture Log CRUD API end to end | [REC-35](https://linear.app/reclaimconstruction/issue/REC-35/add-daily-moisture-log-crud-api) | [x] | `Add daily moisture log CRUD API` |
| 2 | Add current-data moisture-log PDF generation | [REC-36](https://linear.app/reclaimconstruction/issue/REC-36/add-daily-moisture-log-pdf-generation) | [ ] | — |
| 3 | Add the complete iOS moisture-log CRUD workflow | [REC-37](https://linear.app/reclaimconstruction/issue/REC-37/add-daily-moisture-log-ios-workflow) | [ ] | — |
| 4 | Add iOS moisture-log PDF sharing | [REC-38](https://linear.app/reclaimconstruction/issue/REC-38/add-daily-moisture-log-pdf-sharing) | [ ] | — |

## Existing working-tree state

- `.codex/config.toml` was already modified before this pipeline began. It does
  not block planning. Stage 8 must stop for the user's decision if the working
  tree is still dirty before implementation.
