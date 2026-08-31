# Implementation Plan — rec-39-session-exists

**Ticket:** [REC-39 — Session already exists bug](https://linear.app/reclaimconstruction/issue/REC-39/session-already-exists-bug)
**Upstream artifact:** [`metaplan.md`](./metaplan.md) — scope, provenance, out-of-scope list
**Deferred to:** [REC-41](https://linear.app/reclaimconstruction/issue/REC-41/support-two-factor-and-password-reset-sign-in-flows) (two-factor / password-reset flows)

> **Revision 2.** Rewritten after a cold plan critique. AD-5 was inverted and
> would have produced the opposite of the intended behavior in both realistic
> failure cases; AD-3 rested on a false premise. Both are corrected below, along
> with seven smaller findings. See §Revision history.

---

## Goal

Make the mobile app's authentication boundary correct in both directions, and stop
it from destroying valid sessions when the auth service is merely unreachable.

The reported symptom — Clerk rejecting sign-in with `session_exists` — is one
consequence of a broader defect: **the app cannot distinguish "the auth service is
unreachable" from "you are not signed in", and resolves that ambiguity by
destroying the session.**

## Non-goals

- Two-factor and password-reset **flows** (REC-41). Step 5 ships copy only.
- The `isClerkAPIResponseError` / `longMessage` cleanup in `sign-in.tsx`'s catch
  block (REC-41). Step 5 adds one `session_exists` branch and nothing else there.
- Tenant-scoping the line-item writes in SQL; handler context-getter `ok` checks;
  raw `ApiError.message` in screen-level error states; retry amplification. All
  recorded in `metaplan.md` §"Out of scope".
- Any new mobile test harness. See §Test strategy.

---

## Implementation overview

### The mental model

Three facts about the current code produce every defect in this plan:

1. **The only auth check in the routing tree is `mobile/app/index.tsx`**, which
   runs only at the `/` route. Both route groups (`(auth)` and `(app)`) render
   whatever they are asked to, regardless of session state.
2. **Signing out is two ordered steps** — revoke on Clerk's servers, then clear
   the device. Clerk awaits the first before the second, so a failed revoke leaves
   the session live locally. `app/_layout.tsx` fires this without awaiting and
   discards the result.
3. **"No token" is used to mean "signed out"**, but `getToken()` also returns
   `null` when a Clerk request fails, and the Go API returns `401` when *it* cannot
   reach Clerk. Both are read by the client as a dead session.

### Terms

- **Route group** — an Expo Router directory in parentheses, e.g. `(auth)`. It
  shares a `_layout.tsx` across its screens without contributing to the URL.
- **`LoadingGuard`** — the component in `app/_layout.tsx:111` that renders a
  spinner until Clerk reports `isLoaded`, and only then renders `<Slot />`.
  **Every route in the app renders beneath it.**
- **Auth error** — the app's `AuthError` class (`lib/api.ts`). It means *the user
  is not signed in* and triggers app-wide sign-out.
- **FAPI** — Clerk's Frontend API, the service the mobile SDK calls for tokens,
  sign-in, and sign-out.

### End-to-end flow after this plan

```
request → getAuthToken()
            ├─ token             → proceed
            ├─ null + signed out → AuthError → sign out (step 1) → /sign-in
            ├─ null + signed in  → ordinary retryable error (NOT a sign-out)
            └─ FAPI unreachable  → ClerkRuntimeError(network_error), retryable

Go API → fetchJSONWebKey()
            ├─ key set fetched, kid present → verify
            ├─ key set fetched, kid absent  → errUnknownKeyID → 401
            └─ key set fetch failed (any)   → 503

route render → LoadingGuard (isLoaded) → group layout guard (isSignedIn) → screen
```

---

## Architecture decisions

### AD-1 — Guards live in each group's `_layout.tsx`, not in a shared component

Every screen in a group already renders through its layout, so the layout is the
one place a rule cannot be bypassed. A shared `<RequireAuth>` wrapper would have to
be remembered at each use site — the failure mode we are fixing. `app/index.tsx`
stays as-is: `/` belongs to neither group and still needs to route somewhere.

### AD-2 — Guards do not check `isLoaded`

`LoadingGuard` (`app/_layout.tsx:111-123`) returns a spinner while `!isLoaded` and
only renders `<Slot />` once Clerk has loaded. Group layouts render beneath
`<Slot />`, so **`isLoaded` is guaranteed true wherever a guard runs.** Adding a
redundant check would imply a state that cannot occur.

> If `LoadingGuard` is ever removed or moved below the groups, both guards must
> add an `isLoaded` check or they will bounce users on every cold start.

### AD-3 — A failed sign-out keeps the user in the app; it does not clear locally

Clerk **does** expose a local-only clear: `setActive({ session: null })` is public
and documented (*"If `null`, the current session is deleted"*). This plan
deliberately does not use it.

A local-only clear deselects the session but **leaves it in `client.sessions`**,
which is exactly the server-side condition that makes `signIn.create()` return
`session_exists`. Using it on a failed revoke would hand the user a sign-in screen
that rejects them — reintroducing REC-39, the bug this ticket exists to fix.

So when the server revoke fails, the honest options are to leave the user signed in
and tell them, or to send them to a login screen that cannot work. This plan chooses
the former. It also composes with AD-1: if the session is still live, the `(auth)`
guard would bounce the user straight back to `/(app)`, so not navigating avoids a
redirect loop at the source.

> This supersedes metaplan item 3's "clear local state anyway" phrasing. The scope
> is unchanged; the realization is not.

### AD-4 — Step 1 must land before step 2

The guards are safe **only because** sign-out either leaves `isSignedIn === false`
or leaves the user in the app (AD-3). Landing step 2 first would introduce the
redirect loop AD-3 describes. This ordering is load-bearing, not cosmetic.

### AD-5 — 401 vs 503 turns on whether we obtained the key set, not on Clerk's status code

`clerkjwt.GetJSONWebKey` fetches the **entire** key set and then scans it in
process (`clerk-sdk-go/v2@v2.5.1/jwt/jwt.go:270-283`):

```go
jwks, err := jwksClient.Get(ctx, &jwks.GetParams{})
if err != nil { return nil, err }          // transport / API failure
...
return nil, fmt.Errorf("missing json web key")   // plain error — kid not in set
```

Therefore:

- An **unknown key ID** — a forged, stale, rotated-out, or foreign-instance token —
  produces a **plain error with no Clerk type attached**.
- A **failure to reach Clerk**, a bad `CLERK_SECRET_KEY`, or rate limiting produces
  a **`*clerk.APIErrorResponse` carrying a 4xx/5xx**.

Keying the decision on `HTTPStatusCode` would invert both cases: forged tokens would
return 503 (client retries forever, never signs out) and a bad secret key or a 429
would return 401 (every user signed out at once — precisely what metaplan item 8
exists to prevent).

The correct question is *did we obtain the key set at all*. We therefore stop using
`clerkjwt.GetJSONWebKey`, call the JWKS endpoint ourselves, and separate the lookup
from the fetch so each maps to its own status.

### AD-6 — The sign-in notice travels outside route params

`handleAuthError` currently passes its "Session expired" message as a route param,
and `sign-in.tsx:17` seeds state from it on mount. Once step 2 lands, a declarative
`<Redirect>` from the `(app)` guard can reach the sign-in screen **without params**
and race the imperative `router.replace` that carries them — whichever commits
second wins, so the message can vanish.

The notice moves to a small module (`lib/signInNotice.ts`) that the sign-in screen
reads and clears on mount. It then survives regardless of which navigation wins, and
the two mechanisms stop competing.

---

## Ordered steps

Each step is one commit and must leave the repo green.

---

### Step 1 — Make sign-out clear session and cached data reliably

**Outcome.** Sign-out either completes fully (session revoked, user routed to
sign-in, cached data cleared) or fails visibly, leaving the user signed in and
informed. It never silently half-completes, and never wedges the auth-error handler.

**Depends on.** None.

**Files.**
- `mobile/lib/signInNotice.ts` *(new)*
- `mobile/lib/signInNotice.test.ts` *(new)*
- `mobile/app/_layout.tsx`
- `mobile/app/(auth)/sign-in.tsx`
- `mobile/app/(app)/settings.tsx`

**Changes.**

1. New module `lib/signInNotice.ts` (AD-6) — a module-level `string | null` with
   `setSignInNotice(message)` and `consumeSignInNotice(): string | null`, where
   consuming clears it. No React, no dependencies; mirrors `lib/logger.ts` in style.
2. In `AuthedProviders` (`app/_layout.tsx`), add an `isSignedInRef` alongside the
   existing `signOutRef` (`:40-41`), so `handleAuthError` can tell whether a
   sign-out is already under way:
   ```ts
   const { signOut, isSignedIn } = useAuth();
   const isSignedInRef = useRef(isSignedIn);
   isSignedInRef.current = isSignedIn;
   ```
   `handleAuthError` may reference `queryClient` **directly** — no ref. It is
   created by `useState` further down the component body, but the handler only
   ever *runs* asynchronously from a cache `onError`, long after that line has
   executed, so there is no initialization hazard.
3. Rewrite `handleAuthError` (`app/_layout.tsx:43-50`):
   - **Return early when `isSignedInRef.current` is already false.** A sign-out is
     then already in flight or complete, a navigation is already under way, and
     "Session expired" would be the wrong message on a deliberate sign-out. This
     is what makes the deliberate-sign-out case correct by construction rather
     than by React scheduling — see the invariants below.
   - `setSignInNotice('Session expired. Please sign in again.')` **before**
     awaiting the sign-out. `sign-in.tsx` reads the notice once, in its `useState`
     initializer, so it must be in place before that screen can *mount* — and
     Clerk's `signOut` flips `isSignedIn` *inside* its promise, which can
     re-render the `(app)` guard and mount sign-in before the `await`
     continuation runs. Setting it afterwards would work only by luck.
   - Await the sign-out, bounded by a 10-second `Promise.race`. The timeout
     guarantees the flag resets and the user gets feedback; it does not cancel
     Clerk's request.
   - **Success** — `router.replace('/(auth)/sign-in')` (no params), **then**
     `queryClient.clear()`.
   - **Failure or timeout** — `consumeSignInNotice()` to discard the pending
     notice (the user stays in the app per AD-3, so nothing should be left
     queued), `logger.error` with the cause, then an `Alert` reading
     `Couldn't sign out` / `Check your connection and try again.`
     **Do not navigate and do not clear the cache** (AD-3).
   - **Always** — reset `isHandlingAuthError = false` on every path, timeout
     included.
4. In `sign-in.tsx`, seed the error state from `consumeSignInNotice()` instead of
   `params.error` (`:17`). Remove the now-unused `useLocalSearchParams` import if
   nothing else in the file uses it.
5. In `settings.tsx` `handleSignOut` (`:105-108`), apply the same shape:
   - Hoist `const queryClient = useQueryClient();` into the component body —
     calling it inside the handler violates rules-of-hooks and fails lint.
   - Bound the sign-out with the same 10-second race.
   - Add a `signingOut` state that disables the Sign Out row while it is in
     flight. Clerk's FAPI client retries with backoff, so an offline tap (M8) can
     sit for tens of seconds; without this the user taps repeatedly and fires
     concurrent revokes.
   - On success: `router.replace('/sign-in')` then `queryClient.clear()`.
     On failure: the same `Alert`, stay on Settings, do not clear.

**Invariants and failure behavior.**
- `isHandlingAuthError` **must** be reset on every exit path. If it sticks `true`,
  every later auth error in the process is silently dropped (`app/_layout.tsx:44`)
  until the app is force-quit. This is a current bug, not a hypothetical.
- **A deliberate sign-out must never display "Session expired."** Two defenses,
  both required. `handleAuthError` returns early when Clerk already reports
  signed out (change 3), which covers it regardless of scheduling. And navigation
  precedes the cache clear (below), which keeps the refetch from firing at all.
  The `settings.tsx` path never touches `isHandlingAuthError`, so without the
  early return a stray refetch there would run `handleAuthError` in full and stamp
  the message onto a healthy sign-out. M10 is the check.
- **Navigate before clearing the cache, never the reverse.** `QueryClient.clear()`
  notifies mounted observers, which rebuild and immediately refetch. Clearing
  while the authenticated screens are still mounted fires those refetches against
  a just-revoked session.
- The cache is cleared **only** when sign-out succeeded. Clearing on failure would
  blank the screens of a user who is still signed in.

**Tests.** `lib/signInNotice.test.ts` — set-then-consume returns the message;
a second consume returns `null`; consume with nothing set returns `null`.

**Verification.** Standard commands. Plus M4 (see §Verification).

**Commit message.** `Make sign-out clear session and cached data reliably`

---

### Step 2 — Guard auth and app route groups by session state

**Outcome.** The sign-in screen is unreachable while signed in, and the
authenticated screens are unreachable while signed out — via any entry point,
including `reclaim://` deep links and cold start. **This is the fix for REC-39.**

**Depends on.** Step 1 (AD-4 — load-bearing).

**Files.**
- `mobile/app/(auth)/_layout.tsx`
- `mobile/app/(app)/_layout.tsx`

**Changes.**

1. `(auth)/_layout.tsx` — read `isSignedIn` from `useAuth()`; when true, return
   `<Redirect href="/(app)" />`; otherwise return the existing `<Stack>` unchanged.
2. `(app)/_layout.tsx` — read `isSignedIn` from `useAuth()`; when false, return
   `<Redirect href="/(auth)/sign-in" />`; otherwise return the existing `<Stack>`
   with all its `Stack.Screen` options unchanged.
3. Leave `app/index.tsx` exactly as it is (AD-1).

**Invariants and failure behavior.**
- Do not add an `isLoaded` check (AD-2).
- Do not alter the existing `<Stack>` configuration in either file — screen titles,
  header options and `headerBackVisible` must survive verbatim.
- The `(auth)` guard must redirect to `/(app)`, not to `/`, to avoid a needless
  extra hop through `index.tsx`.
- `useAuth().isSignedIn` is typed `boolean | undefined`. Branch on the explicit
  boolean (`isSignedIn === true` / `!isSignedIn`) rather than relying on coercion,
  so `npm run typecheck` stays green under typed routes.

**Tests.** None — component code, see §Test strategy.

**Verification.** Standard commands. Plus M1, M2, M3 — **M1 and M2 are the ticket's
acceptance check.**

**Commit message.** `Guard auth and app route groups by session state`

---

### Step 3 — Distinguish unreachable auth service from invalid credentials

**Outcome.** A missing token or an unreachable Clerk no longer destroys a valid
session, and the API's status codes tell the client which of the two happened.

**Depends on.** Step 1 (the sign-out it triggers must be correct first).

**Files.**
- `mobile/app/_layout.tsx`
- `mobile/lib/api.ts`
- `internal/middleware/auth.go`
- `internal/middleware/auth_internal_test.go`

**Changes.**

*Mobile*

1. Add `experimental={{ rethrowOfflineNetworkErrors: true }}` to `ClerkProvider`
   (`app/_layout.tsx:129`). Without it, clerk-js swallows FAPI failures and resolves
   `null`. Note the offline branch it controls is guarded by
   `window.navigator.onLine`, which is **undefined in React Native** — so today
   *every* failed FAPI call resolves `null`, not merely offline ones. See
   §Failure semantics for the consequences this flag has beyond `getToken`.
2. In `useApiClient` (`lib/api.ts:83`), destructure `isSignedIn` alongside
   `getToken` and hold it in a ref, matching the `signOutRef` pattern at
   `app/_layout.tsx:40-41`. A query function captured before the session died would
   otherwise read a stale `isSignedIn` from its closure:
   ```ts
   const { getToken, isSignedIn } = useAuth();
   const isSignedInRef = useRef(isSignedIn);
   isSignedInRef.current = isSignedIn;
   ```
3. Rewrite `getAuthToken` (`:85-89`) so a null token is only an `AuthError` when
   Clerk also reports signed-out:
   ```ts
   const token = await getToken(options);
   if (token) return token;
   if (!isSignedInRef.current) throw new AuthError();
   throw new Error('Could not obtain an auth token');
   ```
   The plain `Error` is retryable and does **not** trigger sign-out. A
   `ClerkRuntimeError` thrown by change 1 propagates the same way, untouched.

*Go API*

4. Replace `fetchJSONWebKey` (`internal/middleware/auth.go:48-50`) so the fetch and
   the lookup fail distinguishably (AD-5). Add a sentinel and a pure lookup helper:
   ```go
   // errUnknownKeyID means Clerk returned a usable key set but it contains no key
   // with the ID the token names — a forged, stale, rotated-out, or
   // foreign-instance token. The client's fault.
   var errUnknownKeyID = errors.New("unknown jwt key id")

   // errEmptyKeySet means Clerk answered without usable keys. Never the client's
   // fault, so it must not produce a 401.
   var errEmptyKeySet = errors.New("empty jwt key set")

   func findKeyByID(set *clerk.JSONWebKeySet, kid string) (*clerk.JSONWebKey, error)

   func fetchJSONWebKey(ctx context.Context, kid string) (*clerk.JSONWebKey, error)
   ```
   - `fetchJSONWebKey` calls `(&jwks.Client{Backend: clerk.GetBackend()}).Get(ctx,
     &jwks.GetParams{})`, wraps any error as `fmt.Errorf("fetch jwks: %w", err)`,
     and delegates to `findKeyByID`.
   - `findKeyByID` returns `errEmptyKeySet` when `set == nil || len(set.Keys) == 0`,
     the matching key when present, and `fmt.Errorf("%w: %s", errUnknownKeyID, kid)`
     when a non-empty set has no match.
   - **An empty key set is a fetch failure, not an unknown key.**
     `jwks.Client.Get` always returns a non-nil resource, and the backend only
     errors on HTTP >= 400 — so a 200 carrying an empty or shape-changed body (an
     interposed proxy, an API-version mismatch, a Clerk edge returning nothing)
     arrives as `err == nil` with `set.Keys == nil`. Mapping that to 401 would
     reject *every* request from *every* user and sign the whole fleet out — the
     exact failure metaplan item 8 exists to prevent. Only `errUnknownKeyID` may
     ever reach 401.
   - Do **not** keep calling `clerkjwt.GetJSONWebKey` — it collapses both failures
     into indistinguishable plain errors, which is the defect AD-5 describes.
5. Add the status mapping:
   ```go
   func jwkFetchErrorStatus(err error) int {
       if errors.Is(err, errUnknownKeyID) {
           return http.StatusUnauthorized
       }
       return http.StatusServiceUnavailable
   }
   ```
6. At the `keys.get` failure site (`auth.go:148-158`), call it. Return
   `echo.NewHTTPError(status, "invalid token")` for 401 and
   `echo.NewHTTPError(status, "authentication service unavailable")` for 503. Log
   503 at `slog.ErrorContext` (infrastructure failure worth alerting on), keep 401
   at `slog.WarnContext`. Replace the existing comment, which currently explains why
   a non-client fault returns 401.
7. Leave the `Decode` (`:139-146`) and `Verify` (`:160-172`) failure paths at 401 —
   those are genuinely the client's fault.

**Invariants and failure behavior.**
- `AuthError` is thrown from exactly two conditions after this step: a null token
  while signed out (change 3), **and** a second consecutive 401 in `request()` /
  `downloadFile` (`lib/api.ts:103`, `:156`). The retry-once-on-401 logic
  (`:99-107`) is **unchanged** — AD-5 makes its inference sound rather than
  replacing it.
- A 503 reaches the client as an ordinary `ApiError`, is retried by TanStack Query,
  and surfaces through the existing error policy. No client change is needed for it.

**Tests.** In `internal/middleware/auth_internal_test.go`:

`TestFindKeyByID` — **this is the case AD-5 turns on:**
- set containing the requested `kid` → returns that key, no error
- non-empty set without the `kid` → `errors.Is(err, errUnknownKeyID)` is true
- set with `Keys` empty → `errors.Is(err, errEmptyKeySet)` is true
- `nil` set → `errors.Is(err, errEmptyKeySet)` is true

`TestJWKFetchErrorStatus`:
- `errUnknownKeyID`, and a `fmt.Errorf("%w", errUnknownKeyID)` wrapping it → `401`
- `errEmptyKeySet` → `503` *(Clerk answered with nothing usable — not the client's
  fault, must not sign users out)*
- a plain transport error (`errors.New("dial tcp: connection refused")`) → `503`
- `*clerk.APIErrorResponse{HTTPStatusCode: 401}` → `503` *(bad secret key — must
  not sign users out)*
- `*clerk.APIErrorResponse{HTTPStatusCode: 429}` → `503` *(rate limited)*
- `*clerk.APIErrorResponse{HTTPStatusCode: 500}` → `503`

> `errUnknownKeyID` must be the **only** input to `jwkFetchErrorStatus` that
> yields 401. Any future error added to this path defaults to 503 by design.

**Verification.** Standard commands. Plus M6, M7, M8.

**Commit message.** `Distinguish unreachable auth service from invalid credentials`

---

### Step 4 — Use Clerk's maintained SecureStore token cache

**Outcome.** An unreadable keychain entry yields a clean signed-out state instead of
throwing during session restore, and the entry survives device lock.

**Depends on.** None.

**Files.** `mobile/app/_layout.tsx`

**Changes.**

1. Delete the hand-rolled `tokenCache` object (`:26-33`).
2. Import Clerk's: `import { tokenCache } from '@clerk/clerk-expo/token-cache';`
   (verified present at
   `mobile/node_modules/@clerk/clerk-expo/dist/token-cache/index.js`).
3. Remove the now-unused `expo-secure-store` import if nothing else in the file
   uses it.

**Invariants and failure behavior.** Clerk's implementation catches read failures,
deletes the poisoned entry, and returns `null`; it also passes
`keychainAccessible: AFTER_FIRST_UNLOCK`. Do not re-wrap or re-implement either.
The export is typed `TokenCache | undefined`; if `npm run typecheck` objects at the
`ClerkProvider` prop, narrow at the use site rather than casting.

**Tests.** None — configuration change.

**Verification.** Standard commands. Plus M5.

**Commit message.** `Use Clerk's maintained SecureStore token cache`

---

### Step 5 — Handle sign-in outcomes the app currently drops

**Outcome.** A sign-in blocked by a stale session recovers on its own, and a sign-in
that needs a step the app cannot perform tells the user what to do instead of
printing a Clerk enum.

**Depends on.** None.

**Files.**
- `mobile/lib/signInStatus.ts` *(new)*
- `mobile/lib/signInStatus.test.ts` *(new)*
- `mobile/app/(auth)/sign-in.tsx`

**Changes.**

1. New pure module `lib/signInStatus.ts` exporting
   `describeSignInStatus(status: string): string`, mapping:
   - `needs_second_factor` → two-factor is required but not supported in the app
     yet; contact your administrator
   - `needs_new_password` → the password must be reset before signing in; contact
     your administrator
   - `needs_first_factor` → additional verification is required; contact your
     administrator
   - anything else → a generic "couldn't complete sign-in, please contact your
     administrator"

   Copy names the obstacle and the next action, and must not contain the raw status.
2. In `sign-in.tsx`, replace the `else` branch (`:36-37`) with
   `setError(describeSignInStatus(result.status))` plus a `logger.error` carrying
   the raw `result.status`.
3. Add a `session_exists` recovery branch to the catch (`:38-41`). When the Clerk
   error code is `session_exists`, call `signOut()` from `useClerk()` and retry
   `handleSignIn` **once**; if the retry also fails, fall through to the normal
   error display. Guard the retry with a local flag so it cannot recurse.

   Rationale: this makes the ticket's acceptance independent of whether the guards
   cover the original (never-confirmed) cause. It is a safety net, not the fix —
   step 2 is the fix.

**Invariants and failure behavior.**
- The raw status must appear in logs and never on screen.
- The `session_exists` retry runs **at most once** per sign-in attempt. An
  unbounded retry would spin against a session that cannot be revoked.
- The rest of the catch block — `isClerkAPIResponseError` / `longMessage` — stays
  as it is; that cleanup is REC-41.

**Tests.** `lib/signInStatus.test.ts` — one case per mapped status plus one unknown
status, asserting the copy is non-empty and does not contain the input string.

**Verification.** Standard commands. Plus M9.

**Commit message.** `Handle sign-in outcomes the app currently drops`

---

### Step 6 — Preserve existing tenant name when Clerk lookup fails

**Outcome.** A failed Clerk organization lookup can no longer blank a company's name
for an entire tenant.

**Depends on.** None.

**Files.**
- `db/queries/tenants.sql`
- `internal/store/` *(regenerated by `sqlc generate` — commit the result)*
- `internal/integration/` *(one new test; match the existing file layout)*

**Changes.**

1. In `UpsertTenant` (`db/queries/tenants.sql:4-5`), preserve a non-empty stored
   name:
   ```sql
   ON CONFLICT (clerk_org_id) DO UPDATE
     SET name = COALESCE(NULLIF(EXCLUDED.name, ''), tenants.name)
   ```
   `tenants.name` is `TEXT NOT NULL` (`db/migrations/000001_init.up.sql:4`), so
   there is no NULL-versus-empty subtlety: `NULLIF` converts `''` to NULL purely to
   drive `COALESCE`.
2. Run `sqlc generate` and commit the regenerated files.
3. Leave `fetchClerkOrgName` (`auth.go:290-296`) as-is. Returning `""` rather than
   blocking sign-in is correct; the defect was the write, not the fetch.

**Invariants and failure behavior.**
- Inserting a brand-new tenant with an empty name must still store `''`, not fail.
  `COALESCE`/`NULLIF` affect only the conflict branch.
- A non-empty incoming name must still overwrite the stored one — renaming an org
  in Clerk must continue to propagate on the next provisioning or org-switch request.

**Tests.** One integration test in `internal/integration/`:
1. Upsert a tenant with name `"Acme Restoration"`.
2. Upsert the same `clerk_org_id` with name `""`; assert the stored name is still
   `"Acme Restoration"`.
3. Upsert the same `clerk_org_id` with name `"Acme Water Damage"`; assert it updated.

**Verification.** Standard commands **plus** the integration suite:
`go test -tags=integration -v -count=1 -timeout=120s ./internal/integration/...`
(requires Docker).

**Commit message.** `Preserve existing tenant name when Clerk lookup fails`

---

## Test strategy

**Mobile — no new harness.** The project has two mobile test files
(`lib/dates.test.ts`, `lib/roomPhotos.test.ts`), both pure-logic units under Jest.
There is no component or hook testing harness in use, and adding React Native
Testing Library is a tooling decision outside this ticket (decided with Dallin during
planning). Therefore:

- Logic that can be a pure function is extracted into `lib/` and unit-tested — which
  is why steps 1 and 5 create `lib/signInNotice.ts` and `lib/signInStatus.ts` rather
  than inlining.
- Component and hook behavior (steps 2, 3, 4) is verified by lint, typecheck, and the
  manual simulator checks in §Verification.

**Go — behavioral, through existing seams.** Step 3's decision logic is split into
two pure functions (`findKeyByID`, `jwkFetchErrorStatus`) and tested directly.
Testing through the full middleware would require hand-crafting a JWT that
`clerkjwt.Decode` accepts; these tests exercise the same decisions at a fraction of
the cost, matching how `extractClerkProfile` is already tested in the same file.
Step 6 is tested through the real database in the integration suite, where the
`ON CONFLICT` behavior actually lives.

### Traceability

| Scope item (metaplan) | Step | Test |
|---|---|---|
| 1 — guard `(auth)` group | 2 | M1 |
| 2 — guard `(app)` group | 2 | M3 |
| 3 — fix sign-out | 1 | `signInNotice.test.ts`, M4, M8 |
| 4 — clear cached data on sign-out | 1 | M4 |
| 5 — null token ≠ signed out | 3 | M6, M7 |
| 6 — Clerk's token cache | 4 | M5 |
| 7 — sign-in status copy | 5 | `signInStatus.test.ts` |
| 8 — 503 not 401 on JWK failure | 3 | `TestFindKeyByID`, `TestJWKFetchErrorStatus` |
| 9 — preserve tenant name | 6 | integration test |
| *(added rev 2)* `session_exists` recovery | 5 | M9 |

---

## Failure semantics and edge cases

| Case | Handling | Step |
|---|---|---|
| Sign-out server revoke fails | User stays signed in, is told, cache untouched (AD-3) | 1 |
| Sign-out never settles | 10s timeout releases the flag and alerts | 1 |
| Concurrent auth errors | Existing `isHandlingAuthError` flag; now reset on every path | 1 |
| **User signed out while on an authenticated screen** | `handleAuthError` navigates and sets the notice; the `(app)` guard may also fire on the same transition. Both land on sign-in, and the notice survives either (AD-6). Cache clears after navigation, so unmounted screens cannot refetch. | 1, 2 |
| Signed-in user opens `/sign-in` | Redirected to `/(app)` | 2 |
| Signed-out user deep-links to `reclaim:///jobs/new` | Redirected to sign-in before the form renders | 2 |
| Cold start, session restoring | `LoadingGuard` holds; guards never see `!isLoaded` (AD-2) | 2 |
| **Cold start with no network** | With `rethrowOfflineNetworkErrors` on, Clerk's load may reject rather than degrade to `null`. If `isLoaded` never becomes true, `LoadingGuard` spins forever and the app is unusable offline. **M7 is the gate; see §Carried risks.** | 3 |
| Device offline, token expired | `ClerkRuntimeError`; retryable; session preserved | 3 |
| **Sign-out while offline** | The revoke always fails, so per AD-3 the user stays signed in and sees "Couldn't sign out". **Accepted** — a session cannot honestly be revoked with no network, and the alternative (a local-only clear) reintroduces REC-39 per AD-3. On a shared device the previous user's data stays on screen until connectivity returns. | 1, 3 |
| Clerk JWKS unreachable | API returns 503; client retries; no sign-out | 3 |
| Bad `CLERK_SECRET_KEY` / Clerk 429 | API returns 503, **not** 401 — no mass sign-out (AD-5) | 3 |
| Token names a key absent from the set | API returns 401; existing retry then sign-out | 3 |
| Keychain entry undecryptable | Clerk's cache deletes it and returns null → clean signed-out | 4 |
| Sign-in blocked by a stale session | One automatic sign-out-and-retry, then normal error display | 5 |
| New tenant, Clerk org fetch failed | Inserts `''`; unchanged behavior | 6 |
| Existing tenant, Clerk org fetch failed | Stored name preserved | 6 |
| Existing tenant, org renamed in Clerk | New name overwrites | 6 |

---

## Verification

**Standard commands** (every step, unless the step names more). These mirror
`.github/workflows/ci.yml` — a step that passes here must not fail CI:

```bash
go build ./...
go vet ./...
go test ./...
golangci-lint run
cd mobile && npx expo lint && npm run typecheck && npm test
```

**Integration suite** (step 6; needs Docker):

```bash
go test -tags=integration -v -count=1 -timeout=120s ./internal/integration/...
```

**Manual simulator checks.** Use this worktree's simulator — `SIMULATOR_UDID` in
`mobile/.env.development` — and confirm the app is attached to this worktree's Metro
(`RCT_METRO_PORT` in the same file) before trusting anything. Capture with
`xcrun simctl io <UDID> screenshot <path>.png`.

| # | Check | Expected | After step |
|---|---|---|---|
| M1 | **REC-39 repro.** While signed in, navigate to sign-in (Metro reload, or `xcrun simctl openurl <UDID> "reclaim:///sign-in"`). | Bounced to the jobs list; login form never shown. | 2 |
| M2 | Sign in end to end from a signed-out state. | Reaches the jobs list; no `session already exists`. | 2 |
| M3 | Signed out, open `reclaim:///jobs/new`. | Sign-in screen, not the New Job form. | 2 |
| M4 | Sign out from Settings; sign in as a second user within 5 minutes. | Second user's jobs and profile — not the first's. | 1 |
| M5 | Cold-launch with an existing session. | Jobs list, not sign-in. | 4 |
| M6 | Airplane mode, app open >60s, trigger a query. | Error state, **still signed in** — not bounced to sign-in. | 3 |
| M7 | **Cold-launch in airplane mode** with a stored session. | App becomes usable — either the restored session or the sign-in screen. **A spinner that never resolves is a failure.** | 3 |
| M8 | **Sign out from Settings in airplane mode.** | "Couldn't sign out" alert; stays on Settings; still signed in. | 1, 3 |
| M9 | Force the stale-session state (sign in on the simulator, clear local state without revoking, attempt sign-in). | Sign-in succeeds after one automatic retry; no `session already exists` shown. | 5 |

> **M1 and M2 are the ticket's acceptance check.** The local repro was never
> confirmed (`metaplan.md` §Open questions), so M1 exercises the state directly
> rather than reproducing whatever originally caused it. M9 covers the case where
> the guards do not.

---

## Explicit assumptions

1. **`LoadingGuard` stays above both route groups.** AD-2 depends on it.
2. **`*clerk.APIErrorResponse` is returned (possibly wrapped) for Clerk API errors**
   in clerk-sdk-go v2.5.1, and plain errors otherwise. `errors.As`/`errors.Is` handle
   wrapping; the step 3 tests confirm both directions.
3. **`useAuth().isSignedIn` is a reliable signed-out signal.** It already backs
   `app/index.tsx`'s redirect. Read through a ref in `api.ts` to avoid stale closures.
4. **No caller depends on `UpsertTenant` blanking a name.** Grep found the single
   call site at `auth.go:233`.
5. **Enabling `rethrowOfflineNetworkErrors` does not break cold-start session
   restore.** This is the one assumption verified only by reading the bundle. **M7
   is its gate** — see §Carried risks.

---

## Carried risks

- **M7 is a genuine unknown.** If enabling `rethrowOfflineNetworkErrors` leaves
  `isLoaded` false forever on an offline cold start, `LoadingGuard` spins and the app
  is unusable with no network. If M7 fails, **stop and raise it** rather than
  improvising: the likely remedies (a timeout escape in `LoadingGuard`, or scoping
  the flag differently) are design changes, not fixes to slot into step 3.
- **The original repro is unconfirmed.** M1 verifies the *state* is fixed, not that
  whatever Dallin hit is gone. Step 5's `session_exists` recovery is the hedge. If
  REC-39 still recurs, the remaining candidates are a Clerk publishable/secret key
  mismatch between worktrees, or simulator clock drift — both of which now surface as
  a *visible* sign-out failure (step 1) rather than silently.
- **The 10-second sign-out timeout is a judgment call**, not a measured value. It
  bounds the stuck-flag failure, so being generous is safe.
- **Steps 2 and 4 have no automated coverage** by decision. M1–M5 are the gate.

---

## Revision history

**Revision 2** — after cold plan critique. Changes:

| Finding | Change |
|---|---|
| AD-5 inverted 401/503 for both realistic cases | AD-5 rewritten around fetch-vs-lookup; step 3 replaces `clerkjwt.GetJSONWebKey` with an explicit JWKS fetch plus `errUnknownKeyID`; tests rewritten, including the previously-missing critical case |
| AD-3 rested on a false premise (`setActive({session:null})` does exist) | Decision kept, reasoning replaced — a local-only clear leaves the session in `client.sessions`, reintroducing REC-39 |
| Offline flag affects all Clerk calls, not just `getToken` | Documented in step 3; new edge-case rows for offline cold start and offline sign-out; new checks M7, M8; new carried risk |
| Guards race the imperative navigation; notice lost | New AD-6; notice moves to `lib/signInNotice.ts` |
| Cache cleared before navigating causes a refetch storm | Order reversed, with the reason stated as an invariant |
| Verification omitted `typecheck` and `golangci-lint` | Both added to standard commands |
| `useQueryClient()` called inside a handler | Hoisted into the component body |
| `isSignedIn` read from a stale closure | Ref pattern, matching `signOutRef` |
| Self-contradicting `AuthError` invariant; wrong `queryClientRef` rationale | Both corrected |
| *(Dallin's call)* `session_exists` never handled | Recovery branch added to step 5; step renamed |

---

## Upstream impact

None. `metaplan.md` remains accurate as the scope fence. AD-3 refines how metaplan
item 3's "clear local state anyway" is realized — the phrasing assumed an approach
that would reintroduce this ticket's bug — without changing that item's scope or
intent. Step 5 gained the `session_exists` recovery branch, which is new work
relative to metaplan item 7, added on Dallin's explicit direction during the stage 7
checkpoint.
