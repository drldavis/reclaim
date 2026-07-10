# Plan: Wire Maestro into Reclaim as an AI-Driving Tool

**Status:** Not started. This plan is meant to be handed to an agent (or human)
with no prior context on this work — read it start to finish before touching
anything.

## Background (read this first)

A feasibility investigation already happened and lives at
[`docs/tasks/maestro-ai-driving-feasibility.md`](./maestro-ai-driving-feasibility.md).
Read that report in full before starting — this plan assumes its conclusions
and doesn't re-derive them. Short version: Reclaim is a Go API + Expo/React
Native app (`mobile/`). Today, AI agents verify UI changes with
`mobile/scripts/screenshot.mjs` (osascript + `xcrun simctl` — deep-links to a
screen, screenshots it). That script can only *look*, not *interact*: it
can't tap, type, or scroll, so navigation wiring goes untested, and its
osascript keystrokes steal window/keyboard focus from whoever is typing in
their editor at the time. Maestro (mobile.dev) can drive the app
interactively (tap/type/scroll/read) via the Simulator's accessibility layer
without stealing focus, and ships an official `maestro mcp` server designed
for exactly this "agent explores and writes throwaway flows" use case.

**The investigation was done in a cloud sandbox with no iOS Simulator, no
Android emulator, and a restricted network — nothing below was ever run
against a live simulator or this app.** All conclusions are from reading
Maestro's actual driver/MCP source code, not from watching it work. **Step 1
below is a mandatory go/no-go validation spike for that reason — do not skip
straight to Steps 2–4 on the assumption the report's predictions hold.**

## Prerequisites

- A machine with Xcode + a bootable iOS Simulator (or Android Studio + an
  emulator with hardware acceleration). This cannot be done in a headless
  cloud sandbox.
- Java 17+ (`java -version`) — Maestro CLI requires it.
- Maestro CLI installed: `curl -fsSL "https://get.maestro.mobile.dev" | bash`,
  then confirm with `maestro --version`. (On macOS, `brew tap
  mobile-dev-inc/tap && brew install mobile-dev-inc/tap/maestro` also works.)
- The usual Reclaim dev setup: `make docker-up` + `make dev` (repo root),
  `cd mobile && npm run ios`, simulator signed in per root `CLAUDE.md`'s
  logging-in-for-testing credentials.
- Reclaim's iOS bundle ID is `construction.reclaim` and its deep-link scheme
  is `reclaim://` (both from `mobile/app.json`).

## Step 1 — Validate against the real app (go/no-go spike, do this first)

Do this manually in a terminal before writing any config. Goal: confirm the
investigation report's predictions actually hold for this app.

1. Boot the simulator and sign in (`cd mobile && npm run ios`, then sign in
   per root `CLAUDE.md` if needed).
2. Run `maestro mcp --no-viewer` in one terminal (or use `maestro hierarchy`
   / `maestro test` ad hoc from a second terminal — either is fine for this
   spike).
3. Confirm, and write down the actual results:
   - A device is discoverable (`list_devices` tool, or `maestro hierarchy`
     targets the booted sim without `--device` disambiguation needed).
   - `- launchApp: { appId: construction.reclaim }` (no `clearState`) does
     **not** sign the user out — Clerk session should survive.
   - `- openLink: "reclaim://"` (and a job-detail deep link if a job exists)
     navigates correctly.
   - `maestro hierarchy` (or `inspect_screen`) output for the jobs list
     screen: does it show `txt` values matching visible text, and are
     NativeWind-styled `Pressable`/`TextInput` elements identifiable at all
     (some `class`/`resource-id`, even if generic)? Save a sample dump.
   - **Focus:** while a flow is mid-run, try typing in a separate editor
     window. Confirm the Simulator window does not activate/steal focus and
     no keystrokes land in the wrong place.
   - Rough latency: time a `tapOn` + `inspect_screen` round trip once the
     MCP session is warm (second and later calls, not the first cold one).
4. **If any of the above contradicts the report** (session doesn't persist,
   focus is stolen, hierarchy is too sparse to be useful, latency is
   unacceptably high even when warm) — **stop, don't proceed to Steps 2–4**,
   and report back what actually happened so the plan can be revised.
5. If it all checks out, proceed.

## Step 2 — Register `maestro mcp` as a project MCP server

1. Create `.mcp.json` at the repo root:
   ```json
   {
     "mcpServers": {
       "maestro": {
         "command": "maestro",
         "args": ["mcp", "--no-viewer"]
       }
     }
   }
   ```
2. **Open decision — do not default silently, ask the user:** should
   `.mcp.json` be checked into git (team-wide, but requires `maestro` on
   every contributor's `PATH`) or kept local/gitignored (opt-in per
   developer)? The feasibility report recommends checked-in but flags this
   as needing a human call.
3. Document the `maestro` CLI as a prerequisite somewhere onboarding-visible
   — likely the "Commands" or a new "Mobile UI driving" section in root
   `CLAUDE.md` or `mobile/CLAUDE.md`, alongside the existing screenshot-tool
   docs.
4. Restart the Claude Code session and confirm `mcp__maestro__*` tools
   (`list_devices`, `run`, `inspect_screen`, `take_screenshot`, `cheat_sheet`)
   are available.

## Step 3 — Add the `drive-ui` command

Create `.claude/commands/drive-ui.md`, following the existing convention in
`.claude/commands/reload-sim.md` and `.claude/commands/verify-ui.md`. Use
this content as the starting draft (adjust based on what Step 1 actually
found — e.g. real `device_id` format, actual hierarchy shape):

```markdown
# drive-ui

Interactively drive the running Expo dev-client app via Maestro to verify
navigation, taps, forms, and scrolling — use this instead of blind
osascript keystrokes when you need the app to actually *do* something,
not just look right on one screen.

## When to use

- Verifying a button/link actually navigates where it should (not just
  that the destination screen renders via deep link).
- Filling a form, ticking a checkbox, scrolling a list, then checking result.
- Any interaction `npm run screenshot` can't exercise because it only
  deep-links and captures.

Use `npm run screenshot` instead when you only need a static, pixel-comparable
capture against `mobile/designs/*.png` — see the coexistence note below.

## Prerequisites

- iOS Simulator running and signed in (`cd mobile && npm run ios`), same as
  for the screenshot workflow.
- The `maestro` MCP server available (`mcp__maestro__*` tools). If not
  connected, tell the user to check `.mcp.json` and that `maestro` is on PATH.

## Workflow

1. `mcp__maestro__list_devices` → note the `device_id` (booted simulator).
2. `mcp__maestro__inspect_screen` with that `device_id` to see the current
   hierarchy before guessing at a selector. Copy `txt` values verbatim —
   never invent button text from a screenshot.
3. `mcp__maestro__run` with inline `yaml` for one small step at a time, e.g.:
   ```yaml
   - launchApp:
       appId: construction.reclaim
   - tapOn: "New Job"
   ```
   Do not pass `clearState: true` — the simulator is expected to already be
   signed in via Clerk, and clearing state would sign it out.
4. Re-run `inspect_screen` after every interaction that changes the screen —
   don't chain multiple taps blind.
5. Prefer `- openLink: "reclaim://jobs/<id>"` to jump straight to a screen
   before interacting with it (same `reclaim://` scheme as
   `mobile/scripts/screenshot.mjs`), rather than navigating by hand through
   several taps.
6. When you're done and want a design-comparable capture of the resulting
   screen, switch to `npm run screenshot <screen> --reload` rather than
   Maestro's own `takeScreenshot` — see coexistence note.

## Writing flow YAML — quick reference

- `tapOn: "Exact Text"` — full-string match, case-insensitive regex. A
  partial string does NOT match; anchor with `.*` for dynamic text.
- `inputText: "value"` — types into the currently focused field; `tapOn` the
  field first.
- `scroll` / `scrollUntilVisible: { element: { text: "..." } }`
- `back` — Android/iOS back navigation.
- Call the `cheat_sheet` tool for anything not covered here rather than
  guessing syntax.

## Known selector gaps in this app

Icon-only controls (e.g. the settings gear on the jobs list, `Checkbox`
squares) have no text selector unless `accessibilityLabel` has been added
(see the accessibility-labels task). Use `inspect_screen` bounds and a
positional selector for anything not yet labeled, or flag to the user that
the control needs one.

## Coexistence with `npm run screenshot`

Maestro is for "does the interaction work." `npm run screenshot` stays the
design-comparison tool (deterministic, ID-resolved from Postgres, matched
against `mobile/designs/*.png`). Don't replace one with the other. Maestro's
own `takeScreenshot` command is fine as a cheap in-flow sanity check but
isn't a substitute for the `verify-ui` skill's screenshot step.
```

## Step 4 — Targeted accessibility labels for icon-only controls

Scope: **only controls with no visible text at all.** Do not touch any
button/link that already has a `Text` label — those already work as Maestro
selectors and don't need this.

1. Audit for icon-only controls. One is already confirmed from the
   feasibility investigation:
   - `mobile/app/(app)/index.tsx:128-135` — the settings gear icon
     (`Ionicons name="settings-outline"` inside a bare `Pressable`, no label).

   The investigation did **not** fully read these — check them too before
   deciding the full scope:
   - `mobile/app/(app)/jobs/[id]/rooms/new.tsx`
   - `mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx`
   - `mobile/app/(app)/jobs/[id]/edit.tsx`
   - `mobile/app/(app)/settings.tsx`
   - `mobile/components/SelectItemSheet.tsx`
   - `mobile/components/LineItemSheet.tsx`
   - `mobile/components/ui/checkbox.tsx` (the check-square itself has no
     text; currently only reachable via an adjacent label, which happens to
     work today because RN touch bubbling lets a tap on the label hit the
     parent `TouchableOpacity` — confirm this is true everywhere `Checkbox`
     is used without a `label` prop, if any such usage exists).

   Search pattern: `Pressable`/`TouchableOpacity` wrapping an icon
   (`Ionicons`, etc.) with no sibling `Text` and no existing
   `accessibilityLabel`.

2. For each one found, add a plain `accessibilityLabel` prop — this is a
   standard React Native prop, no new dependency, no new component:
   ```tsx
   <Pressable
     onPress={() => router.push('/settings')}
     accessibilityLabel="Settings"
     style={{ paddingHorizontal: 8, paddingVertical: 4 }}
   >
   ```
3. This is a small, visible-nothing change (accessibilityLabel doesn't
   render) but it does touch production component files — per root
   `CLAUDE.md`'s working conventions, if the scope turns out to be larger
   than a handful of one-line prop additions, check with the user before
   proceeding rather than expanding scope unilaterally.
4. Verify:
   - `npm run screenshot` on affected screens — pixels should be unchanged.
   - `mcp__maestro__inspect_screen` (or `maestro hierarchy`) on the same
     screens — the new label should now appear as `a11y`.

## Step 5 — Cross-reference in existing docs

- Add a short pointer in root `CLAUDE.md` and/or `mobile/CLAUDE.md` near the
  existing screenshot-verification docs, clarifying the boundary: Maestro
  (`drive-ui`) for interaction, `npm run screenshot` (`verify-ui`) for visual
  design comparison. Keep `.claude/commands/verify-ui.md` itself unchanged —
  its workflow doesn't need to change.

## Explicitly out of scope

- Do not adopt the community `mobile-mcp` project — the official `maestro
  mcp` server is the better fit and is already the plan.
- Do not add `testID`/`accessibilityLabel` to buttons that already have a
  unique visible text label — selectors already work for those.
- Do not modify `mobile/scripts/screenshot.mjs` or
  `.claude/commands/verify-ui.md`'s workflow.

## Risks / things to flag back to the user, not silently resolve

- If Step 1 contradicts any prediction in the feasibility report, stop and
  report it rather than proceeding.
- The `.mcp.json` checked-in-vs-local decision (Step 2.2).
- Maestro's MCP surface is newer/actively evolving in upstream Maestro
  (their own `studio` command was recently deprecated in favor of a separate
  desktop app) — pin a specific Maestro CLI version once this is adopted,
  rather than tracking whatever `get.maestro.mobile.dev` installs at the
  time, and note that pinned version in the CLAUDE.md docs added in Step 5.
