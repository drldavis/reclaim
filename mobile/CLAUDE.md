# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

This file covers the `mobile/` app specifically. See the repo-root `CLAUDE.md` for the backend API and overall system architecture.

## Commands

```bash
npm start              # expo start --dev-client
npm run ai-start         # same as `npm start`, tethered to the current worktree (`wt step tether`) so it's auto-killed if the worktree is removed — use this instead of `npm start` when starting Metro yourself
npm run ios             # build & run on iOS simulator (dev client)
npm run ai-build         # same as `npm run ios`, tethered to the current worktree
npm run android         # build & run on Android
npm run web              # Expo web bundle
npm run lint             # expo lint (ESLint, flat config + eslint-config-expo)
npm run storybook        # dev client with on-device Storybook enabled (EXPO_PUBLIC_STORYBOOK_ENABLED=true)
```

There is no Jest/unit test setup in this app — verification is via Storybook (component states) and the screenshot scripts (full-screen visual checks against `designs/`).

### Screenshot verification

Required after any UI change (see project CLAUDE.md at repo root). Needs the iOS simulator running and signed in, and `make docker-up` running so the script can resolve job/room IDs from Postgres directly via `DATABASE_URL` (read from `.env.local`).

```bash
npm run screenshot <screen>            # single screen, e.g. job-detail
npm run screenshot:flow <flow>          # multi-step journey, e.g. jobs
npm run screenshot:all                  # every screen
npm run screenshot -- job-detail --id <uuid>             # override auto-resolved IDs
npm run screenshot -- room-detail --id <uuid> --room-id <uuid>
```

Screens/flows are defined in `scripts/screenshot.config.mjs`. The script (`scripts/screenshot.mjs`) drives the simulator via `osascript`/`xcrun simctl` — reloads the app, opens a `reclaim://` deep link, waits for render, then captures to `mobile/screenshots/` (gitignored). Compare results against the mockups in `designs/`.

Prefer the Maestro CLI (`maestro --device <UDID> …`) for interaction and `xcrun simctl io <UDID> screenshot` for everyday verification captures — see the repo-root `drive-ui` command and the root `CLAUDE.md`'s "Interactive UI Driving" section (the Maestro MCP server was removed for silently driving the wrong simulator; don't re-add it). The scripts above stay for deterministic design comparison against `designs/`. When adding an icon-only control (no visible text), give it an `accessibilityLabel`, and never wrap screen content in an `accessible` container (`Pressable` with `onPress` defaults to `accessible={true}`; pass `accessible={false}` on wrapper/dismiss-layer Pressables and on `BottomSheetModal`) — otherwise the whole subtree collapses into one node for both VoiceOver and Maestro.

### Authentication in Maestro

Before creating any sign-in automation, reuse `maestro/sign-in.yaml`. Run it with the repository's test credentials via `EMAIL` and `PASSWORD` environment variables. Create a custom sign-in flow only after confirming that the existing flow cannot cover the needed authentication state; state why in the task update.

When driving the UI with Maestro and a target element has no accessibility label (e.g. a text input that only exposes its placeholder as `hintText`, which is not a valid Maestro selector), **add an `accessibilityLabel` to the component instead of tapping by coordinates**. Coordinate taps silently break when the keyboard or other layout shifts move the element (taps land on nothing, typed text goes nowhere), and the label fixes VoiceOver at the same time.

## Architecture

### Providers and auth gating (`app/_layout.tsx`)

Provider order: `GestureHandlerRootView` → `BottomSheetModalProvider` → `ClerkProvider` (token cache backed by `expo-secure-store`) → navigation `ThemeProvider` → `AuthedProviders` (TanStack `QueryClientProvider`) → `LoadingGuard` (blocks render on `<Slot/>` until Clerk's `isLoaded`).

The `QueryClient`'s `QueryCache`/`MutationCache` `onError` handlers specifically catch `AuthError` (thrown by `lib/api.ts` on a null token or HTTP 401): they call Clerk's `signOut()` and redirect to `/(auth)/sign-in` with an error message. A module-level `isHandlingAuthError` flag guards against duplicate sign-outs when several in-flight queries 401 simultaneously. Non-auth query errors retry up to 2 times; `AuthError` never retries.

`app/index.tsx` is the only route outside the `(auth)`/`(app)` groups — it reads `useAuth()` and redirects to one or the other.

### Route groups (Expo Router)

- `(auth)/` — unauthenticated stack, currently just `sign-in.tsx`.
- `(app)/` — authenticated stack (gating happens in the root layout, not here). Nested dynamic segments follow `jobs/[id]/rooms/[roomId]` — when adding a route, mirror this nesting rather than flattening params into one screen.

### State management

- **Server state**: TanStack Query exclusively, via hooks in `lib/hooks/`. Query keys follow `['jobs']`, `['jobs', id]`, `['jobs', id, 'line-items']` — invalidate the narrowest key that covers what changed.
- **UI state**: local component state / `useRef` (e.g. the draft value in `LineItemSheet`). There is no global UI-state store — don't assume `lib/store.ts` exists.
- **Forms**: React Hook Form on create/edit screens.
- **Auth**: Clerk (`@clerk/clerk-expo`), token injected per-request — never read Clerk state directly in a hook when `useApiClient()` already handles it.

### API client (`lib/api.ts`)

`useApiClient()` returns `{ get<T>(), post<T>(), put<T>(), patch<T>(), del() }`, each pulling a fresh token from Clerk and prefixing requests with `${EXPO_PUBLIC_API_URL}/api/v1`. Throws `AuthError` on a missing token or a 401 response — this is what the root layout's error handlers key off, so don't swallow it in individual hooks.

### Data hooks (`lib/hooks/`)

Notable non-trivial one: `useRoomView(jobId, roomId)` — combines the line-items query and job-detail query and exposes mutations for save-value/add-item/remove-item/delete-room. Line item values (`LineItemValue`: count + booleans + selections) are edited as a draft inside `LineItemSheet` and PUT whole on Done — there is no dirty-tracking in the hook. The job detail screen reuses this hook with the `"job"` sentinel as the room ID for job-level items.

### Catalog (`lib/catalogItems.ts`)

84 hardcoded items transcribed from the paper demo sheet (`docs/images/demo_sheet.png`), no backend catalog endpoint in MVP. Each `CatalogItem` carries display metadata consumed by `LineItemSheet`: `unit` (SF/LF/HR), `booleans` (checkbox names — every item includes `After Hours`), `selections` (pick-one groups as `string[][]`), and `unitBySelection` for the one item whose unit depends on the selected choice. Items are split by `isJobLevel` (job-level values are stored server-side under the `"job"` sentinel key in `item_data` — see repo-root CLAUDE.md). `ROOM_ITEMS`/`JOB_ITEMS` are pre-filtered exports; prefer those over filtering the raw array again, and use `findCatalogItem`/`unitForValue` for lookups.

### Design system (`components/ui/`)

All primitives are re-exported from `components/ui/index.ts` — import from there, not from individual files. Current set: `Badge`, `Button`, `Card`/`CardContent`/`CardHeader`/`CardTitle`, `Checkbox`, `DateInput`, `EmptyState`, `FAB`, `FieldRow`, `Input`, `ListItem`, `QuantityInput`, `Radio`, `Separator`, `StatusPill`, `Text`. `Sheet` exists but is commented out of the index — Reanimated v4 is incompatible with it under Expo Go, so don't re-enable it without checking that constraint first.

Feature-level (non-`ui/`) components like `SelectItemSheet` and `LineItemSheet` live directly under `components/`.

Styling is NativeWind/Tailwind (`tailwind.config.js`, `global.css`); use the `cn()` helper from `lib/cn.ts` rather than string-concatenating class names, since it registers the project's custom color tokens for correct conflict resolution. Color tokens themselves are defined once in `lib/colors.ts` and consumed via `useTheme()` (`lib/theme-context.tsx`) or directly through Tailwind classes — `lib/theme.md` documents the palette and usage rules (e.g. amber is the only brand accent, used for at most one element per screen).

### Storybook

Stories live alongside their component in `components/ui/*.stories.tsx`. Config is in `.storybook/`; Metro toggles it on via `EXPO_PUBLIC_STORYBOOK_ENABLED` (set by `npm run storybook`), wired in `metro.config.js` alongside the NativeWind transform.
