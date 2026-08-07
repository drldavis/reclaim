# Implementation Plan — Searchable Jobs (REC-32)

**Ticket:** [REC-32](https://linear.app/reclaimconstruction/issue/REC-32/searchable-jobs) — "Make jobs searchable with a search bar at the top of the jobs list."
**Branch:** `dallinrldavis/rec-32-searchable-jobs`
**Upstream artifacts:** `metaplan.md` only. Stages 1–5 were deliberately skipped; the
decisions that would have lived in a requirements doc are recorded here under
[Decisions](#decisions) and [Explicit assumptions](#explicit-assumptions).

---

## Goal & non-goals

**Goal.** A search bar pinned at the top of the jobs list that filters jobs by the
fields a user identifies a job by. Matching happens in Postgres, not in the client.

**In scope**

- A `search` query parameter on the existing `GET /api/v1/jobs` endpoint.
- Case-insensitive, multi-token substring matching over insured first name, insured
  last name, property address, and claim number.
- A pinned search input on the jobs list screen, debounced, with a distinct
  no-results state.
- Fixing the pre-existing bug where the jobs list never requests page 2
  (see [Step 8](#step-8--jobs-list-screen)).

**Non-goals**

- No new endpoint, no new table, no migration.
- No fuzzy/typo-tolerant matching, no relevance ranking, no search-term highlighting.
- No trigram or full-text index (see [Decisions](#decisions), D3).
- No change to how the ACTIVE / OTHER sections are split or ordered.

---

## Implementation overview

### Why this exists

The jobs list is the app's home screen. Today it renders every job the tenant has, in
`created_at DESC` order, split into an ACTIVE section and an OTHER section. Once a
contractor accumulates more than a screenful of jobs, the only way to reach a specific
one is to scroll. Search makes a known job directly reachable.

### End-to-end flow

```
User types "smith maple" in the search bar
  │
  ▼
index.tsx        searchInput state updates immediately (input stays responsive)
  │                └─ 300ms debounce ─┐
  ▼                                   ▼
useJobsList(debouncedSearch)   query key ['jobs','list',{search:'smith maple'}]
  │                            keepPreviousData → old rows stay on screen
  ▼
GET /api/v1/jobs?limit=20&offset=0&search=smith%20maple
  │
  ▼
handler.List             reads c.QueryParam("search"), passes the raw string down
  │
  ▼
service.ListJobs         trim → cap length → split on whitespace → cap token count
  │                      → escape LIKE metacharacters → wrap each in %…%
  │                      → []string{`%smith%`, `%maple%`}  (nil when search is blank)
  ▼
store.ListJobsByTenant   concat_ws(' ', first, last, address, claim)
  │                        ILIKE ALL($search_patterns)
  ▼
[]*store.Job → JSON array → rendered into the ACTIVE / OTHER sections
```

### Existing behavior vs. proposed behavior

| Concern | Today | After this change |
|---|---|---|
| `GET /jobs` params | `limit`, `offset` | `limit`, `offset`, `search` |
| `service.ListJobs` signature | `(ctx, tenantID, limit, offset)` | `(ctx, tenantID, search, limit, offset)` |
| List query key (mobile) | `['jobs']` | `['jobs', 'list', { search }]` |
| Reaching job 21+ | Impossible — `fetchNextPage` is never called | `onScroll` near-bottom handler requests the next page |
| Empty-list copy | Always "No jobs yet" | "No jobs yet" when unsearched; no-match copy when searching |

---

## Decisions

Only decisions that constrain implementation. Each was confirmed with the user.

| # | Decision | Rationale / consequence |
|---|---|---|
| **D1** | Searchable fields are `insured_first_name`, `insured_last_name`, `property_address`, `claim_number` | What a user identifies a job by. Insurance company, policy number, and adjuster fields are deliberately excluded as noise. All four are nullable — `concat_ws` skips NULLs. |
| **D2** | Multi-token AND matching via `ILIKE ALL(text[])` | `"smith maple"` must find a Smith on Maple St. One array parameter, so no dynamic SQL construction and no variable placeholder count. |
| **D3** | No index in this ticket | Tenant-scoped `ILIKE` over a contractor's job table (hundreds, low thousands of rows) is a cheap scan behind the existing `jobs(tenant_id)` index. A `pg_trgm` GIN index would need a migration and is premature. Recorded in [Deferred](#deferred--out-of-scope). |
| **D4** | Search matches against a single concatenated haystack, not per-column | Lets one token match one field and another token match a different field. Per-column matching cannot express that without a combinatorial `WHERE`. |
| **D5** | Query parameter is named `search` | Descriptive over terse (`q`), consistent with the codebase's naming. |
| **D6** | Pagination bug fixed minimally, keeping the `ScrollView` | An `onScroll` near-bottom check is ~10 lines. Converting to `SectionList` would force reworking the `ListCard` wrapper and its border-between-rows styling — out of proportion to this ticket. |
| **D7** | Search bar pinned below the header, outside the `ScrollView` | Always reachable regardless of scroll position. |
| **D8** | List query key becomes `['jobs', 'list', { search }]` | Required to keep `useDeleteJob`'s deliberate `exact: true` invalidation working. See [Step 6](#step-6--jobs-list-hook). |

---

## Ordered steps

### Step 1 — SQL query and regeneration

**Outcome.** `ListJobsByTenant` accepts an optional array of LIKE patterns and returns
only jobs whose concatenated searchable fields match every pattern.

**Depends on.** None.

**Files.** `db/queries/jobs.sql` (modify), `internal/store/jobs.sql.go` (regenerated —
never hand-edit).

**Changes.**

1. Replace the `ListJobsByTenant` query with:

   ```sql
   -- name: ListJobsByTenant :many
   SELECT * FROM jobs
   WHERE tenant_id = $1
     AND (
       sqlc.narg('search_patterns')::text[] IS NULL
       OR concat_ws(' ',
            insured_first_name,
            insured_last_name,
            property_address,
            claim_number
          ) ILIKE ALL(sqlc.narg('search_patterns')::text[])
     )
   ORDER BY created_at DESC
   LIMIT $2
   OFFSET $3;
   ```

2. Run `sqlc generate` from the repo root.
3. **Verify the generated parameter type.** `ListJobsByTenantParams` should gain
   `SearchPatterns []string`. If sqlc emits a different type (e.g.
   `pgtype.FlatArray[string]`), keep the generated type and adapt Step 2's
   construction to it rather than editing generated code.

**Invariants and failure behavior.**

- `tenant_id` stays the first predicate. Search is an additional filter, never a
  replacement — a search must not widen results beyond the caller's tenant.
- `LIMIT`/`OFFSET` remain `$2`/`$3` so the generated struct keeps its `Limit` and
  `Offset` field names and existing callers do not churn.
- Ordering stays `created_at DESC` for searched and unsearched calls alike. There is
  no relevance ranking (D3).
- A NULL `search_patterns` short-circuits to "no filter". A **non-NULL but empty**
  array would make `ILIKE ALL` vacuously true and also return everything — harmless,
  but Step 2 must still send NULL rather than an empty array so the two cases cannot
  diverge.

---

### Step 2 — Service layer: term to patterns

**Outcome.** `ListJobs` accepts a raw user-typed search string and converts it into
the pattern array the store expects, with LIKE metacharacters neutralized.

**Depends on.** Step 1.

**Files.** `internal/service/job.go` (modify).

**Changes.**

1. Change the signature to
   `ListJobs(ctx context.Context, tenantID, search string, limit, offset int32) ([]*store.Job, error)`.
2. Add unexported constants `maxSearchLength = 100` and `maxSearchTokens = 10`.
3. Add an unexported helper that converts a raw term to patterns:

   ```go
   // buildSearchPatterns converts a raw user-typed search term into LIKE patterns, one
   // per whitespace-separated token. Returns nil for a blank term, which the query
   // treats as "no filter".
   func buildSearchPatterns(raw string) []string {
       trimmed := strings.TrimSpace(raw)
       if trimmed == "" {
           return nil
       }
       if runes := []rune(trimmed); len(runes) > maxSearchLength {
           trimmed = string(runes[:maxSearchLength])
       }
       tokens := strings.Fields(trimmed)
       if len(tokens) > maxSearchTokens {
           tokens = tokens[:maxSearchTokens]
       }
       patterns := make([]string, 0, len(tokens))
       for _, token := range tokens {
           escaped := strings.ReplaceAll(token, `\`, `\\`)
           escaped = strings.ReplaceAll(escaped, "%", `\%`)
           escaped = strings.ReplaceAll(escaped, "_", `\_`)
           patterns = append(patterns, "%"+escaped+"%")
       }
       return patterns
   }
   ```

4. Pass `SearchPatterns: buildSearchPatterns(search)` into `store.ListJobsByTenantParams`.

**Invariants and failure behavior.**

- **Backslash must be escaped first.** Escaping `%` or `_` before `\` would
  double-escape the backslashes introduced by those replacements, turning a search
  for `%` into a search for `\%` and breaking the match. This ordering is the single
  most likely thing to get silently wrong in this step.
- No `ESCAPE` clause is added to the SQL. Postgres `LIKE`/`ILIKE` already treat
  backslash as the escape character by default, and because patterns arrive as bound
  parameters there is no string-literal parsing to interfere. See
  [Carried risks](#carried-risks).
- Truncation is by **rune**, not byte — slicing a byte at `maxSearchLength` could
  split a multi-byte character and produce invalid UTF-8.
- A blank or whitespace-only term returns `nil`, making the search a no-op. It is
  never a validation error.
- Over-long terms and excess tokens are silently truncated, not rejected. These caps
  bound query cost; they are not user-facing validation.

**Tests.** See [T1–T8](#service-unit-tests).

---

### Step 3 — Handler: accept the parameter

**Outcome.** `GET /api/v1/jobs?search=…` reaches the service.

**Depends on.** Step 2.

**Files.** `internal/handler/job.go` (modify, `List` at line 23).

**Changes.**

1. Read `search := c.QueryParam("search")` alongside the existing `limit`/`offset`
   parsing. `QueryParam` returns `""` when absent, which Step 2 already treats as
   "no filter" — no presence check needed.
2. Pass it through: `h.svc.ListJobs(c.Request().Context(), tenantID, search, limit, offset)`.

**Invariants and failure behavior.**

- No new error paths. A malformed or absurd `search` value cannot produce a 4xx; it
  produces an empty result set. Existing `mapServiceError` handling is unchanged.
- Existing `limit` clamping (max 100) is untouched.

---

### Step 4 — Service unit tests

**Outcome.** Term-to-pattern conversion is verified through `ListJobs` without a
database.

**Depends on.** Step 2.

**Files.** `internal/service/job_search_test.go` (create).

**Changes.**

1. Define a fake store that records the `*store.ListJobsByTenantParams` it receives
   and returns an empty slice. Follow the existing pattern in
   `internal/service/job_remove_room_test.go:21` — implement the full `jobStore`
   interface, with `panic("unexpected …")` bodies for every method except
   `ListJobsByTenant`.
2. Drive each case through `svc.ListJobs(...)` and assert on the captured
   `SearchPatterns`. Do not call `buildSearchPatterns` directly — the observable contract
   is what reaches the store.

**Tests.** See [T1–T8](#service-unit-tests).

---

### Step 5 — Integration tests

**Outcome.** Matching semantics are verified against real Postgres.

**Depends on.** Steps 1–3.

**Files.** `internal/integration/jobs_search_test.go` (create).

**Changes.**

1. Add the `//go:build integration` tag, matching the other files in the package.
2. **Seed a dedicated tenant and user** via `testQueries.UpsertTenant` /
   `UpsertUser`, following `internal/integration/tenant_isolation_test.go:21`. This is
   mandatory: `TestAPI` asserts exact job counts against the shared global tenant
   (`api_test.go:465`), so seeding search fixtures there would break it.
3. Create fixture jobs through the API with `doRequestAs`, then exercise
   `GET /api/v1/jobs?search=…` as that tenant.

**Tests.** See [T9–T19](#integration-tests).

---

### Step 6 — Jobs list hook

**Outcome.** `useJobsList` takes a search term, caches per term, and keeps the
previous results on screen while a new term loads.

**Depends on.** Step 3.

**Files.** `mobile/lib/hooks/useJobsList.ts` (modify),
`mobile/lib/hooks/useDeleteJob.ts` (modify).

**Changes.**

1. Change the signature to `useJobsList(search: string = '')`.
2. Change the query key from `['jobs']` to `['jobs', 'list', { search }]` (D8).
3. Append the term to the request when non-empty:
   `` `/jobs?limit=${PAGE_SIZE}&offset=${pageParam}` + (search ? `&search=${encodeURIComponent(search)}` : '') ``
4. Add `placeholderData: keepPreviousData` (imported from `@tanstack/react-query`) so
   the list does not empty out between terms.
5. In `useDeleteJob.ts:21`, change
   `invalidateQueries({ queryKey: ['jobs'], exact: true })` to
   `invalidateQueries({ queryKey: ['jobs', 'list'] })` — a prefix match, with
   `exact` removed. Update the trailing comment to explain the new key: the prefix
   sweeps every search variant of the list while still never touching `['jobs', id]`
   or its children.
6. **Deduplicate by `id` when flattening pages:**

   ```ts
   const jobs = Array.from(
     new Map((query.data?.pages ?? []).flat().map((job) => [job.id, job])).values(),
   );
   ```

   Offset pagination against a `created_at DESC` ordering has no stable cursor. Until
   this ticket `fetchNextPage` was never called, so the flaw was unreachable; Step 8
   makes it live. Concrete failure: two crew members share a tenant, A creates a job,
   and B — whose list is already loaded — scrolls past row 20. B's page-2 request uses
   `offset=20`, but the insert shifted every row down one, so the job formerly at index
   19 is returned again and the job at index 39 is skipped. `Section` then renders
   `key={job.id}` twice (`mobile/app/(app)/index.tsx:89`), React logs a duplicate-key
   warning, and the user sees one job listed twice while another is silently missing.
   No local invalidation covers another user's write. The dedupe also covers rows
   shifting between pages of a search result.

**Invariants and failure behavior.**

- **The delete invalidation must be updated in the same step as the key change.**
  `useDeleteJob` deliberately uses `exact: true` on `['jobs']` — read the comment at
  `useDeleteJob.ts:12-20` before editing. Once the list key is
  `['jobs', 'list', {…}]`, that exact match hits nothing and a deleted job stays
  visible in the list.
- Three other call sites invalidate the `['jobs']` **prefix**, which still covers
  `['jobs', 'list', {…}]` after the key change. Leave all three alone; they are listed
  so the search for consumers is provably complete: `useCreateJob.ts:27`,
  `useUpdateJob.ts:42`, and `mobile/app/(app)/jobs/[id]/edit.tsx:76`.
- `getNextPageParam` is unchanged: it counts loaded rows, which is correct
  per-key, and each search term gets its own cache entry and its own offset sequence.
  Dedupe happens at flatten time, not in the page-param calculation — the server
  offset must keep tracking rows received, not rows kept.

---

### Step 7 — Input primitive: trailing accessory slot

**Outcome.** `Input` can render a control inside its right edge, so the search field
gets a clear button without inline layout code in the screen.

**Depends on.** None.

**Files.** `mobile/components/ui/input.tsx` (modify).

**Changes.**

1. Add an optional `trailingAccessory?: ReactNode` to `InputProps`.
2. Wrap the `TextInput` in a `relative`-positioned `View` and render
   `trailingAccessory`, when present, absolutely positioned against the right edge and
   vertically centered.
3. When `trailingAccessory` is present, add right padding to the `TextInput` so the
   accessory never sits on top of typed text. Compose that conditional class with
   `cn()` from `lib/cn.ts` — string concatenation would not resolve the padding
   conflict correctly against the existing `px-3`.

**Invariants and failure behavior.**

- This is a **shared design-system primitive** used by every form in the app. The
  prop is optional and additive: with `trailingAccessory` omitted, the rendered
  output and classes must be byte-for-byte what they are today. Verify the create and
  edit job forms still look right.
- Keep the existing `accessibilityLabel={props.accessibilityLabel ?? label}` fallback
  on the `TextInput` (`input.tsx:62`) intact. The accessory carries its own label; it
  must not inherit or overwrite the field's.
- The accessory must not swallow taps meant for the field — it occupies only its own
  bounds, not a full-width overlay.

---

### Step 8 — Jobs list screen

**Outcome.** A pinned search bar filters the list; the input never loses focus while
typing; the list pages in as the user scrolls.

**Depends on.** Steps 6 and 7.

**Files.** `mobile/app/(app)/index.tsx` (modify).

**Changes.**

1. Add two pieces of state: `searchInput` (updated on every keystroke, bound to the
   input) and `debouncedSearch` (updated 300ms after typing stops, passed to
   `useJobsList`). Implement the debounce with `useEffect` + `setTimeout` returning a
   `clearTimeout` cleanup — there is no debounce helper in `mobile/lib/`.
2. **Restructure the render so the search bar is always mounted.** The current
   early returns for `isLoading` (line 108) and `error` (line 116) return entirely
   different trees. Move both into the list area *below* the search bar so the input
   is never unmounted. Unmounting it mid-type drops the keyboard and loses focus.

   Branch precedence in the list area, in this exact order:

   1. `isLoading` → spinner
   2. `error` → error text
   3. `jobs.length === 0` **and** `debouncedSearch` non-empty → no-match state (7.7)
   4. `jobs.length === 0` **and** `debouncedSearch` empty → "No jobs yet"
   5. otherwise → the ACTIVE / OTHER sections

   The order matters. Today's file reads the other way around — the empty check sits
   inside the `ScrollView` at line 143 while the loading check is above it — so an
   implementer following the existing shape would put the `length === 0` branch first
   and render "No jobs yet" for the whole duration of the first request on a cold
   start.
3. Render the search bar between `<Stack.Screen>` and `<ScrollView>`, outside the
   scroll view (D7). Use the existing `Input` from `mobile/components/ui` — import
   from `components/ui/index.ts`, not the individual file.
4. Give the input `accessibilityLabel="Search jobs"`, and
   `accessibilityLabel="Clear search"` on the clear button. Required for Maestro and
   VoiceOver: a placeholder is exposed only as `hintText`, which is not a valid
   Maestro selector (see `mobile/CLAUDE.md`).
5. Set `autoCorrect={false}`, `autoCapitalize="none"`, and `returnKeyType="search"`.
6. Show a clear (`✕`) button only when `searchInput` is non-empty, by passing a
   `Pressable` as the `trailingAccessory` prop added in Step 7. Tapping it resets both
   `searchInput` and `debouncedSearch` to `''`. Give it
   `accessibilityLabel="Clear search"` and a hit area of at least 44×44 (the codebase
   already uses this size for header icon buttons — see `index.tsx:132`).
7. Add the no-match empty state: when `jobs.length === 0` and `debouncedSearch` is
   non-empty, render `EmptyState` with no-match copy naming the term instead of the
   "No jobs yet" copy. Keep the existing copy for the genuinely-empty case.
8. Add the pagination handler to the `ScrollView` (D6):

   ```tsx
   scrollEventThrottle={16}
   onScroll={({ nativeEvent }) => {
     const nearBottom =
       nativeEvent.layoutMeasurement.height + nativeEvent.contentOffset.y >=
       nativeEvent.contentSize.height - 400;
     if (nearBottom && hasNextPage && !isFetchingNextPage) fetchNextPage();
   }}
   ```

   Destructure `fetchNextPage`, `hasNextPage`, and `isFetchingNextPage` from
   `useJobsList` — they are already returned (`useJobsList.ts:36-38`) and simply
   unused today.
9. Render a small `ActivityIndicator` at the bottom of the list while
   `isFetchingNextPage` is true.
10. **Reset scroll position when the term changes.** Hold a `useRef<ScrollView>` and
    call `scrollTo({ y: 0, animated: false })` in the same effect that commits
    `debouncedSearch`. Without it: the user scrolls deep enough to load three pages
    (~60 rows), then types "smith". `keepPreviousData` holds those 60 rows mounted at
    the current offset, and when the 4-row result set resolves the content height
    collapses and React Native clamps the offset — the user lands at the bottom of a
    4-row list, having never seen the top of their own search results, or at a
    position that reads as empty. The flow diagram's "old rows stay on screen"
    assumes the user is at the top; nothing else enforces that.

**Invariants and failure behavior.**

- The `hasNextPage && !isFetchingNextPage` guard is load-bearing. Without it,
  `onScroll` fires many times per second and stacks duplicate page requests.
- The ACTIVE/OTHER split and the section count labels keep operating on loaded rows.
  `ACTIVE (n)` is a count of what is loaded, not a tenant-wide total — unchanged from
  today's behavior, and out of scope to fix here.
- Styling uses NativeWind classes and the `cn()` helper from `lib/cn.ts` for any
  conditional class composition, per `mobile/CLAUDE.md`.

---

## Test strategy

Tests derive from the behavior contract above, not from the code that will be
written. Each is verified through a public interface — `ListJobs` for the service
cases, HTTP for the integration cases. The only test double is the store fake in
Step 4, standing in at the database boundary; no internal collaborator is faked.

The mobile app has **no Jest/unit-test setup** (`mobile/CLAUDE.md`). Mobile
verification is screenshot comparison plus a Maestro flow — see
[Verification](#verification).

### Service unit tests

`internal/service/job_search_test.go`, asserting on `SearchPatterns` as captured by
the fake store.

| # | Case | Expected |
|---|---|---|
| T1 | `""` | `nil` — no filter |
| T2 | `"   "` (whitespace only) | `nil` — no filter |
| T3 | `"smith"` | `['%smith%']` |
| T4 | `"  smith   maple  "` (irregular spacing) | `['%smith%', '%maple%']` |
| T5 | `"50%"` | `['%50\%%']` — `%` escaped, not a wildcard |
| T6 | `"a_b"` | `['%a\_b%']` — `_` escaped, not a single-char wildcard |
| T7 | Input as a Go **backtick** literal: `` `back\slash` `` (11 chars) | Expected, also a backtick literal: `` `%back\\slash%` `` (14 chars) — backslash escaped first (Step 2 invariant). **Do not write these as double-quoted Go literals.** `"%back\\slash%"` compiles to the 13-char string `%back\slash%`, where `\s` is a LIKE escape of a plain `s` — that pattern matches `backslash`, asserts the wrong behavior, fails against a correct implementation, and tempts a "fix" to the escaping that reintroduces the exact bug T7 exists to catch. |
| T8 | A term over `maxSearchLength` including multi-byte characters, and a term with more than `maxSearchTokens` tokens | Truncated to the caps; result is still valid UTF-8 |

### Integration tests

`internal/integration/jobs_search_test.go`, against real Postgres, on a dedicated
tenant. Fixture jobs should include one with a literal `%` in a searchable field so
T17 is meaningful.

| # | Case | Expected |
|---|---|---|
| T9 | `search=` omitted entirely | All the tenant's jobs, `created_at DESC` |
| T10 | `search=` blank / whitespace-only | Identical to T9 |
| T11 | Search a first name | Matching job returned |
| T12 | Search a last name | Matching job returned |
| T13 | Search `"first last"` spanning both name columns | Matching job returned — proves the concatenated haystack (D4) |
| T14 | Search a property-address fragment | Matching job returned |
| T15 | Search a claim number | Matching job returned |
| T16 | Search with different casing than stored | Matching job returned — `ILIKE` |
| T17 | Search a term containing `%` | Only jobs containing a literal `%`; a bare `%` search must **not** return every job |
| T18 | Two tokens matching two different fields (e.g. surname + street) | Only the job matching both; a job matching one token only is excluded |
| T19 | Search as tenant B for a string that matches tenant A's job | Empty — tenant scoping survives search |
| T20 | Seed 3 matching jobs, then `GET /jobs?search=…&limit=2&offset=2` | Exactly one row, the correct one, in `created_at DESC` order — search and pagination compose |

### Traceability

| Behavior | Step | Tests |
|---|---|---|
| Optional filter, blank = no-op | 1, 2 | T1, T2, T9, T10 |
| Multi-token AND (D2) | 1, 2 | T4, T13, T18 |
| Concatenated haystack over the four fields (D1, D4) | 1 | T11–T15 |
| Case insensitivity | 1 | T16 |
| LIKE metacharacters neutralized | 2 | T5, T6, T7, T17 |
| Cost caps | 2 | T8 |
| Tenant scoping preserved | 1 | T19 |
| Parameter plumbed through HTTP (D5) | 3 | T11–T19 (all exercise the query param) |
| Search composes with pagination | 1, 3 | T20 |
| Cache key / invalidation (D8) | 6 | Manual — delete a job while a search is active |
| Page dedupe by id | 6 | Manual — needs a concurrent insert; T20 covers the server side |
| Search bar behavior (D7) | 7, 8 | Manual + Maestro |
| Pagination fix (D6) | 8 | T20 server-side; manual in-app — needs >20 jobs |

---

## Failure semantics and edge cases

| Edge case | Handling | Where |
|---|---|---|
| Blank / whitespace-only term | No filter; returns the full list. Never a validation error. | Step 2 |
| Term containing `%` or `_` | Escaped in Go and matched literally. Backslash escaped **first**. | Step 2 |
| Term longer than 100 runes / more than 10 tokens | Silently truncated to bound query cost. | Step 2 |
| Multi-byte character at the truncation boundary | Truncate by rune, not byte. | Step 2 |
| Job with all four searchable fields NULL | `concat_ws` yields `''`, matching no non-empty pattern. The job is simply absent from search results. | Step 1 |
| Search matches nothing | HTTP 200 with `[]`. The screen shows the no-match empty state, not the "No jobs yet" copy. | Steps 1, 8 |
| Term changes while a request is in flight | Previous results stay rendered via `keepPreviousData`; the stale request resolves into its own cache key and is discarded. | Step 6 |
| Rapid typing | 300ms debounce; only the settled term is requested. | Step 8 |
| User is scrolled deep when the term changes | Scroll offset reset to 0 alongside the debounced commit. | Step 8.10 |
| Another user inserts a job, shifting offsets mid-pagination | Pages deduplicated by `id` at flatten time. | Step 6.6 |
| Job deleted while a search is active | Prefix invalidation of `['jobs', 'list']` refetches every search variant. | Step 6 |
| Scroll reaches bottom with a request already in flight | `hasNextPage && !isFetchingNextPage` guard suppresses duplicates. | Step 8 |
| More than 20 matches | Paged in on scroll, same as the unsearched list. | Step 8 |

---

## Verification

Run from the repo root unless noted.

```bash
sqlc generate                  # after Step 1; must leave a clean regeneration
go build ./...
go vet ./...
go test ./...                  # includes the new service unit tests

# Integration (needs Docker; see repo-root CLAUDE.md for the daemon/mirror notes)
go test -tags=integration -v -count=1 -timeout=120s ./internal/integration/...

cd mobile && npx expo lint
```

Then run the `.agents/skills/readability-review` skill once over the completed change
before handing the work back — required by the repo-root `CLAUDE.md` for every
nontrivial change. Do not rerun it solely for a commit or push.

**Manual checks** — this worktree's simulator UDID and Metro port are in
`mobile/.env.development` (`SIMULATOR_UDID`, `RCT_METRO_PORT`). Always pass an
explicit UDID; several worktree simulators are booted at once. Confirm the app is
loading *this* worktree's bundle before trusting any capture.

1. Seed enough jobs to exceed one page (>20) with varied names, addresses, and claim
   numbers.
2. Type a partial name — results narrow, the keyboard stays up, and the input keeps
   focus. **The input losing focus mid-type is the specific regression Step 8.2
   guards against.**
3. Type a surname and a street token together — the cross-field match (T18) holds in
   the UI.
4. Search a term with no matches — the no-match empty state appears, not "No jobs yet".
5. Clear the search — the full sectioned list returns.
6. Scroll to the bottom of an unsearched list — page 2 loads (this never happened
   before this ticket).
7. Delete a job while a search is active — it disappears from the results (D8).
8. Screenshot with `xcrun simctl io <UDID> screenshot <path>.png` and compare against
   `docs/planning/mobile-interface-design.md`.

Drive steps 2–7 with the Maestro CLI via the `drive-ui` command, always with
`--device <UDID>`. Reuse `maestro/sign-in.yaml` for authentication rather than
writing a new sign-in flow.

---

## Explicit assumptions

1. **Job volume per tenant is in the hundreds-to-low-thousands range.** This is what
   makes D3 (no index) correct. If a tenant reaches tens of thousands of jobs, revisit.
2. **Search should span all statuses.** A search matches active, completed, and
   archived jobs alike; results still land in the existing ACTIVE/OTHER sections.
3. **Substring matching is the expectation** — typing `smi` finds `Smith`. Prefix-only
   matching would be faster to index but is not what users expect from a search bar.
4. **`created_at DESC` remains the ordering for search results.** No relevance ranking.
5. **`sqlc.narg` on a `text[]` generates `[]string`.** Step 1.3 verifies this rather
   than assuming it.
6. **The 300ms debounce and the 400px scroll threshold are starting values**, chosen
   to feel responsive without being chatty. Tune during manual verification.

---

## Deferred / out of scope

- **`pg_trgm` GIN index** for fuzzy matching and large-table performance (D3). Needs a
  migration enabling the extension plus similarity-threshold tuning.
- **Full-text search** with `tsvector` — different semantics (word-boundary, stemmed),
  not the substring behavior expected here.
- **Relevance ranking** and search-term highlighting in results.
- **Converting the list to `SectionList`** for proper virtualization (D6). Worth doing
  when the list grows, but disproportionate here.
- **Tenant-wide section counts.** `ACTIVE (n)` counts loaded rows, not all rows —
  pre-existing behavior, untouched.
- **Recent searches / search history.**

---

## Carried risks

| Risk | Detection | Response |
|---|---|---|
| Backslash-last escape ordering ships silently | T7 is the only thing that catches it | Do not skip T7, and write its literals as backticks — see the T7 row for why a double-quoted Go literal asserts the wrong string. |
| `keepPreviousData` masks a genuine load failure | Manual check 4 | Ensure the error branch still renders below the search bar (Step 8.2). |

### Resolved by the stage-7 critique

Two risks carried in the first draft of this plan were checked empirically against
sqlc v1.30.0 with this repo's config and against Postgres 17, and both are settled.
No contingency is needed for either.

- **`sqlc.narg` on `text[]`** generates exactly `SearchPatterns []string`, the two
  `sqlc.narg('search_patterns')` references collapse to a single `$4`, and
  `Limit`/`Offset` keep `$2`/`$3` and their field names. Step 1.3 remains as a cheap
  confirmation, not a live risk.
- **`ILIKE ALL(text[])`** parses and ANDs correctly; the `IS NULL` guard
  short-circuits to "no filter"; an empty array is vacuously true (hence Step 2 sends
  `nil`, never `[]string{}`); and backslash-escaped patterns match literal `%`, `_`,
  and `\` with no `ESCAPE` clause. A bare `%` search returns every row, which is what
  makes T17 a meaningful test rather than a tautology.

---

## Upstream impact

None. Stages 1–5 were skipped by design, and `metaplan.md` needs no revision — the
scope it recorded (server-side search, one paginated endpoint, pagination gap noted as
an open question) matches what this plan implements. The open pagination question it
flagged is resolved here as D6.
