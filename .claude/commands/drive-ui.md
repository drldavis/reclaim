# drive-ui

Interactively drive the running app via the Maestro CLI to verify navigation,
taps, forms, and scrolling — use this instead of blind osascript keystrokes
when you need the app to actually *do* something, not just look right on one
screen.

> **Why the CLI and not the Maestro MCP server:** the MCP was removed
> (2026-07-17) after it silently drove the wrong simulator. Its server holds a
> single driver session on a fixed port (22087) bound to whichever device it
> first attached to, and the per-call `device_id` is ignored — with several
> sims booted (the norm here: one per worktree) every tap/screenshot can
> target a different worktree's app while looking completely normal. The CLI
> starts a driver per invocation for the device you name, so
> `--device <UDID>` actually routes. Revisit if upstream adds real
> multi-device session support.

## When to use

- Verifying a button/link actually navigates where it should (not just that
  the destination screen renders via deep link).
- Filling a form (including line-item quantities/checkboxes/selections in the
  bottom sheets), scrolling a list, then checking the result.
- Any interaction `npm run screenshot` can't exercise because it only
  deep-links and captures.

Use `npm run screenshot` instead when you only need a static, pixel-comparable
capture against `mobile/designs/*.png` — see the coexistence note below.

## Prerequisites

- The `maestro` CLI on PATH (`brew install mobile-dev-inc/tap/maestro`,
  validated against 2.6.1).
- This worktree's Metro running (`cd mobile && npm run ai-start`) and API
  (`make ai-dev`), plus the worktree's dedicated simulator booted — its UDID
  is in `mobile/.env.development` (`SIMULATOR_UDID`). Install the app with
  `npm run ai-build` if it isn't there yet.
- **Confirm the app is loading THIS worktree's bundle before trusting any
  result.** The dev-client launcher screen lists Metro servers; pick the one
  matching this worktree's `RCT_METRO_PORT` (also in `mobile/.env.development`),
  not `localhost:8081` unless that IS this worktree's port. Verify by watching
  this worktree's Metro log for an `iOS Bundled` line. If results look stale,
  plant a temporary marker string in the screen and confirm it appears.
- Simulator signed in (credentials in root `CLAUDE.md`). Fresh installs start
  signed out with an empty per-worktree database — sign in via point taps
  (fields aren't individually selectable on the sign-in screen until you're
  past it) and seed data via SQL against this worktree's Postgres if needed.

## Workflow

1. Pick the device: `xcrun simctl list devices booted`. Always pass
   `--device <UDID>` explicitly — builds boot extra simulators and Maestro
   refuses to guess when several are booted.
2. Inspect before acting:
   `maestro --device <UDID> hierarchy > /tmp/hier.json`, then pull labels with
   `grep -oE '"accessibilityText" : "[^"]{1,60}"' /tmp/hier.json | sort -u`
   (bounds for an element: `grep -A8 '"accessibilityText" : "<label>"' | grep bounds`).
   Copy `accessibilityText` values verbatim — never invent button text from a
   screenshot.
3. Run flows: write YAML to a scratch file and
   `maestro --device <UDID> test flow.yaml`. One small step at a time, and
   re-inspect after every interaction that changes the screen. On forms this
   is mandatory: chained taps outrun the keyboard animation and land on the
   wrong element (a button behind the keyboard "completes" the tap but
   nothing happens — dismiss the keyboard first, then tap).
4. Screenshots: `xcrun simctl io <UDID> screenshot <path>.png`, then Read the
   file. Don't screenshot through Maestro; simctl is per-device and instant.
5. Never pass `clearState: true` — it signs the Clerk session out.
6. Prefer deep links to jump somewhere before interacting:
   `- openLink: "reclaim:///jobs/<id>"` (same scheme as the screenshot tool).
   iOS shows an "Open in “Reclaim”?" system dialog — follow with
   `- tapOn: "Open"`. If the app cold-starts into the dev-client launcher
   instead, tap the entry for this worktree's Metro port first.

## Flow YAML — syntax that actually bit us

- `tapOn: "text"` is a FULL-string, case-insensitive regex. Partial text does
  NOT match — write `tapOn: ".*Add Room.*"`.
- `point` percentages must be integers: `point: "50%,49%"` works,
  `"50%,49.5%"` throws a NumberFormatException. Absolute points
  (`point: "66,216"`, from hierarchy bounds) are often more reliable.
- `inputText` types into the currently focused field — `tapOn` the field
  first. The line-item quantity field is reachable via its placeholder:
  `tapOn: "—"` then `inputText: "42"`.
- When the same text appears twice (e.g. the sheet's "Done" button plus the
  keyboard-accessory "Done"), use a `point` tap on the one you mean.
- LogBox toasts (dev builds) sit at the bottom of the screen and steal point
  taps — dismiss them (tap the toast → "Dismiss") before tapping near the
  bottom edge.
- The iOS photo picker (PHPicker) IS drivable: its tiles expose
  `accessibilityText` like `"Photo, March 30, 2018, 1:14 PM"`; select via a
  point tap on a tile, confirm via the checkmark's bounds.
- `scroll` / `scrollUntilVisible: { element: { text: "..." } }`; `back` for
  back-navigation. Check https://docs.maestro.dev/llms.txt for anything else
  rather than guessing syntax.

## If a screen's elements are invisible to the hierarchy

A container with `accessible={true}` (the React Native default for any
`Pressable` with `onPress`, and the default for `@gorhom/bottom-sheet`)
collapses its whole subtree into one opaque node. The fix is one prop on the
offending container: `accessible={false}`. Already applied to the job-detail
and sign-in keyboard-dismiss wrappers, both bottom sheets, and
`QuantityInput`'s tap-to-focus wrapper — if you hit a new screen whose content
dumps as one concatenated blob, apply the same pattern (it also fixes
VoiceOver for that screen, and changes zero pixels).

Icon-only controls (settings gear, camera/trash header buttons) need an
`accessibilityLabel` to be text-selectable — see the labels added for these;
flag any unlabeled one you find rather than positional-tapping around it.

## Coexistence with `npm run screenshot`

Prefer the Maestro CLI for interaction and `xcrun simctl io <UDID> screenshot`
for everyday verification captures. Reach for `npm run screenshot` when the
capture needs to be deterministic and pixel-comparable against
`mobile/designs/*.png` (the `verify-ui` / `match-design` design-comparison
workflows).
