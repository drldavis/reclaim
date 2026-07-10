# Maestro as an AI-Simulator-Driving Tool — Feasibility Investigation

**Date:** 2026-07-10
**Scope:** Can Maestro (mobile.dev) serve as an *interactive driving tool* for AI coding agents working in this repo — not an e2e test suite. Research only; no app code or dependencies changed.

## Verdict: **Adopt, with caveats**

Maestro is architecturally the right tool for this job, and it ships something better than what the task description anticipated: a first-party `maestro mcp` server purpose-built for exactly the "explore → act → observe" loop an agent needs. It drives iOS/Android through accessibility/XCTest/UIAutomator-style APIs, not OS-level input synthesis, so it structurally cannot steal window or keyboard focus the way the current `osascript` scripts do. Its hierarchy dump is a compact, LLM-tuned JSON that's a strict upgrade over reading screenshots.

The caveat is real and needs to be said plainly: **this investigation ran in a cloud sandbox with no iOS Simulator, no Android emulator, and no GUI at all** (see [Methodology](#methodology-and-a-hard-constraint)). Every claim about latency, hierarchy content, and focus behavior below is backed by reading Maestro's actual source (not just its docs) rather than by watching it drive this app on a screen. That's strong evidence for *how the tool is built*, but it is not the same as clocking a real `tapOn` against the Reclaim dev-client build. **Before wiring this in for daily use, someone with a Mac needs to run the two flows in [Open Questions](#open-questions-needing-a-human-decision) once and sanity-check the numbers.**

---

## Methodology and a hard constraint

This session (Claude Code on the web, Linux container) has:
- no Xcode / `xcrun` / iOS Simulator (`xcodebuild`, `xcrun` not installed — confirmed by direct execution)
- no Android emulator (`/dev/kvm` absent, no Android SDK installed)
- an egress proxy that allows `git clone` over HTTPS but blocks GitHub *release-asset* downloads (`objects.githubusercontent.com` returns "GitHub access to this repository is not enabled for this session") and blocks `get.maestro.mobile.dev` and `dl.google.com` outright

So the official install script (`curl -fsSL https://get.maestro.mobile.dev | bash`) fails here, and a from-source Gradle build of `maestro-cli` also fails (`maestro-android`'s Android Gradle Plugin resolves through `dl.google.com`, which is blocked). I did clone `mobile-dev-inc/maestro` from GitHub successfully (`git clone` itself is allowed) and read the actual CLI/driver/orchestra source rather than relying on documentation — that's the basis for most findings below, cited by file path. Where I could, I traced concrete data flows (e.g., a specific "already running, skip reinstall" fast-path) rather than restating marketing claims.

**None of this is a knock on Maestro** — it's a statement about what could and couldn't be verified from this environment. On a normal macOS dev machine, `curl -fsSL https://get.maestro.mobile.dev | bash` should just work.

---

## Q1 — Ad-hoc driving mechanics

**Claim (source-verified, not timed on real hardware): the official `maestro mcp` server is the right shape for the write→run→observe loop, and it specifically avoids the "pay full startup every call" problem.**

Three ways to invoke Maestro, in increasing fitness for this use case:

1. **`maestro test flow.yaml`** — one-shot CLI invocation. Each call goes through `MaestroSessionManager.newSession(...)` (`maestro-cli/…/command/TestCommand.kt`), which on iOS builds an `IOSDriver` backed by `LocalXCTestInstaller` (`maestro-ios-driver/src/main/kotlin/xcuitest/installer/LocalXCTestInstaller.kt`). That installer has a real fast path: `startXCTestRunner()` logs `"UI Test runner already running, returning"` and skips reinstall/relaunch if the on-device XCTest runner process from a *previous* invocation is still alive on the simulator. So the expensive step (installing + launching the XCTest runner app, wiring up the HTTP bridge on port 22087) is paid once per booted simulator, not once per CLI call — but each `maestro test` invocation still pays fresh JVM startup + session/device-list negotiation, which is the real per-invocation tax for a throwaway-YAML loop.

2. **`maestro test --continuous flow.yaml`** (`-c`, `TestCommand.kt:124`) — watches one flow file, reruns it on save inside the *same* session (same JVM, same driver connection): `TestRunner.runContinuous(maestro, device, flowFile, ...)`. This amortizes both the JVM startup and driver-install cost across edits. Real limitation found in source: continuous mode explicitly rejects multi-file/multi-flow runs (`"Continuous mode is not supported when running multiple flows"`, `TestCommand.kt:496`) — it's edit-one-file-and-rerun-the-whole-thing, not a REPL, and it doesn't let the agent call driver methods individually (tap, then decide what to do next, then type).

3. **`maestro mcp`** (`maestro-cli/…/mcp/McpServer.kt`, `McpCommand.kt`) — starts an MCP server over stdio and keeps a `McpMaestroSessionManager` with a `ConcurrentHashMap<deviceId, McpMaestroSession>` (`McpMaestroSessionManager.kt:31,37`). The **first** `run` or `inspect_screen` call for a `device_id` creates and caches the session (driver install included); **every subsequent tool call in the conversation reuses it** — no re-negotiation, no reinstall, no JVM restart. This is structurally exactly the ad-hoc loop the task describes: write a short inline YAML, call `run` (`{ device_id, yaml: "- tapOn: ..." }`), see the result, write the next call, repeat — all against one warm session. `RunTool.kt`'s own tool description says as much: *"Inline YAML (preferred for exploration/debugging)"*.

I could not measure actual milliseconds for any of these against this repo's Expo dev-client build — there's no simulator here to time it against. Maestro's own `CHANGELOG.md` documents ongoing perf work (e.g. "Replace Android TCP port forwarding with a direct ADB socket for gRPC — around 41% faster on a simple `assertVisible` flow"), which corroborates that per-command round-trips are the thing they optimize, not just cold start — but that's their number on their fixture app, not this one.

**Recommendation:** use `maestro mcp`, not `maestro test`/`--continuous`, as the driving mechanism — see [Q6](#q6--packaging-for-agents).

## Q2 — Reading the screen

**Claim (source-verified): the hierarchy dump is a much richer "eyes" than a screenshot, and it's the option Maestro's own MCP tool description recommends the agent use before guessing at taps.**

`maestro hierarchy` (`PrintHierarchyCommand.kt`) and the MCP `inspect_screen` tool (`InspectScreenTool.kt`) both pull `session.maestro.viewHierarchy()` and render a `TreeNode` tree. The MCP version is specifically tuned for LLM consumption (`ViewHierarchyFormatters.kt`):

- Keys are abbreviated (`b`=bounds, `txt`=text, `rid`=resource-id, `a11y`=accessibility text/content-desc, `hint`=hintText, `cls`=class, `val`=value, `scroll`=scrollable, `c`=children) with a one-time `ui_schema` block explaining the abbreviations and each attribute's default — booleans (`clickable`, `checked`, `focused`, `selected`, `enabled`) are only emitted when non-default, and zero-size/empty-container nodes are filtered out. That's meaningfully denser than a raw accessibility-tree dump.
- The tool's own description (`InspectScreenTool.kt:14-29`) is unusually opinionated and directly addresses the failure mode a screenshot-only workflow has today: *"Always copy `txt` values verbatim from this output; never author them from a screenshot, which is a common source of hallucinated strings (e.g. an element showing a heart icon looks like a 'Favorite' button in a screenshot but has no such text in the hierarchy)."* It also documents that `text:` selectors are full-string regex (`IGNORE_CASE`) — a partial string won't match, so long dynamic strings need a `.*` anchor. This is exactly the kind of detail an agent needs and a screenshot cannot provide at all.
- Per-platform schema: on iOS, `class` (`cls`) reflects the UIKit/RN-bridge class name of the underlying native view — for RN this means things like `RCTView`/`RCTScrollView`/`RCTTextView`-style class names rather than "Pressable" or "NativeWind" (those are JS-level concepts that don't survive to the native accessibility tree). **This is a real limitation I could not verify concretely against Reclaim's screens without a simulator**: I can't show you an actual dump of `mobile/app/(app)/jobs/[id]/index.tsx`'s "Edit" button. What I can say from source: `text`/`a11y` (from RN's `accessibilityLabel`) are what should carry the readable label, `resource-id` (Android) is unlikely to be populated for RN views without an explicit `testID`, and structurally-generic `cls` values mean **text/label content will do most of the identification work in this app**, not class names or resource-ids. See [Q5](#q5--selector-practicality) for what that means concretely for this codebase.

Compared to screenshot-reading (the current `mobile/scripts/screenshot.mjs` workflow): a screenshot answers "does this look right" — Maestro's hierarchy answers "what can I tap, what does it say verbatim, and what are its bounds if the text isn't a safe selector." They're complementary, not substitutes — see [Q7](#q7--coexistence-with-the-screenshot-workflow).

## Q3 — Focus stealing

**Claim (source-verified, high confidence): Maestro's driver architecture does not activate the Simulator window or send OS-level keyboard/mouse events, in any command I found. The current `osascript`-based scripts in this repo are the actual source of focus-stealing today, and that's a Reclaim-specific tooling choice, not something inherent to driving a simulator.**

Evidence, from grepping the entire Maestro source tree (all Kotlin + Swift) for the mechanisms that *would* steal focus:

- **No `osascript`, no macOS `System Events`, no `CGEvent`, no `NSWorkspace`/`activateIgnoringOtherApps`, no `open -a Simulator`** anywhere in the codebase. Zero matches.
- iOS driver path (`McpMaestroSessionManager.kt:113-165`, `LocalXCTestInstaller.kt`): Maestro installs and launches an on-device **XCTest UI-testing runner app** (`maestro-ios-xctest-runner/`, a Swift XCUITest target) onto the simulator via `xcrun simctl`, then talks to it over a local HTTP bridge (`XCTestClient(DEFAULT_XCTEST_HOST="127.0.0.1", DEFAULT_XCTEST_PORT=22087)`). Taps/types/hierarchy-reads are HTTP requests to that on-device process, which uses Apple's `XCUIElement` APIs (`Routes/Handlers/PressButtonHandler.swift`, `TouchRequest.swift`) to synthesize touches *inside the simulator's own accessibility layer* — this is the same mechanism Xcode's own UI testing uses, and it does not require (or touch) the host macOS window server, key events, or the frontmost-app state.
- Android driver path (`maestro-client/src/main/java/maestro/drivers/AndroidDriver.kt`): taps/text input go through `connection.execute(...)` — gRPC calls to an on-device instrumentation server app, over ADB. Also no host-level input synthesis.
- Contrast: this repo's own `.claude/commands/reload-sim.md` and `mobile/scripts/screenshot.mjs:reloadApp()` *do* explicitly do `tell application "Simulator" to activate` followed by `System Events` keystrokes — that's Reclaim's existing tooling stealing focus, not Maestro. Booting a simulator via `xcrun simctl boot` (which Maestro's `DeviceService`/`StartDeviceCommand` can do) does not bring the Simulator.app *window* forward on its own; a window only appears if Simulator.app is separately opened to view it — same as today.

I could not confirm this behavior by literally watching a Simulator window while running a flow (no simulator in this sandbox), so this is architectural/source evidence, not an observed screen recording. It is, however, about as strong as source evidence gets: the *mechanism* used to steal focus (OS-level event injection) is simply absent from the codebase in every driver.

## Q4 — Auth & app state

**Claim (source-verified): a Maestro-driven `launchApp` without `clearState` preserves the existing Clerk session, and deep links work as a first-class command.**

- `LaunchAppCommand` (`maestro-orchestra-models/…/Commands.kt:529-548`) has `clearState: Boolean? = null` and `clearKeychain: Boolean? = null` — both **opt-in**, default `null`/false. A bare `- launchApp: construction.reclaim` does not wipe app storage or Keychain, so `expo-secure-store`'s persisted Clerk token cache (`mobile/app/_layout.tsx`'s `ClerkProvider`, per `mobile/CLAUDE.md`) survives. Note `stopApp` defaults to `true` — `launchApp` does force-stop-then-relaunch the process by default (same as `npm run screenshot`'s reload flow effectively does, and same as backgrounding/foregrounding the app), which is irrelevant to the signed-in state since that's disk-persisted, not in-memory.
- **Deep links**: `OpenLinkCommand` (`Commands.kt:612-632`) is a first-class flow command — `- openLink: "reclaim://jobs/<uuid>"` — matching the `reclaim://` scheme already registered in `mobile/app.json:5` (`"scheme": "reclaim"`) and used today by `mobile/scripts/screenshot.mjs:openUrl()` via `xcrun simctl openurl`. A flow can open straight to a screen before interacting with it, same pattern as the screenshot script's ID-based URLs (`mobile/scripts/screenshot.config.mjs`, not read in this session but referenced by `screenshot.mjs`).

Not verified live: whether the *current* dev-client build's Clerk session actually round-trips through a real `launchApp` (no simulator here to test). Architecturally there's no reason it wouldn't — Maestro doesn't touch Keychain/SecureStore-backed storage unless told to.

## Q5 — Selector practicality

I read the actual screens and design-system components rather than guessing. Two blunt facts up front: **`grep -r "testID" mobile/` returns zero matches, and `grep -r "accessibilityLabel" mobile/` returns zero matches.** Every selector an agent could use today has to come from visible text or NativeWind class-derived layout, because nobody has added accessibility affordances yet.

Where text selectors work fine:
- `Text`-labeled buttons are unambiguous and stable: `"Edit"` / `"Save"` / `"Cancel"` (header actions, `mobile/app/(app)/jobs/[id]/index.tsx:194-224`), `"+ Add Room"`, `"+ Add Job Items"`, `"Generate PDF"`/`"Regenerate"`, `"Delete Job"` (same file), `"New Job"` (`FAB`, `mobile/components/ui/fab.tsx`).
- Form field labels are static text (`FieldRow` renders `label` as a fixed `Text`, `mobile/components/ui/field-row.tsx:41`) — `"First Name"`, `"Address"`, etc. are reliable anchors, but the *input itself* is a bare `TextInput` with no `testID`/`accessibilityLabel` (`field-row.tsx:53-62`) — an agent has to select it positionally (`tapOn: { below: "First Name" }` or similar), not by any identifier of its own.
- Room names, job insured-names, catalog item names are usually unique per screen, so `tapOn: "Kitchen"` works — *usually*. This breaks the moment two rooms share a name (e.g. two "Bedroom"s, which this catalog explicitly allows since rooms are freeform), or on the jobs list where two jobs share an insured name.

Where it breaks down — icon-only controls with no text and no accessibility props:
- The jobs-list header gear icon (`mobile/app/(app)/index.tsx:128-135`, a bare `Pressable` wrapping an `Ionicons` glyph, no label) — a hierarchy dump will show a clickable node with bounds but no `txt`/`a11y`, indistinguishable from any other icon-only control by text selector.
- `Checkbox` (`mobile/components/ui/checkbox.tsx`) — the check-square itself carries no text; it's only reachable via the adjacent `label` text if one is passed (which happens to be true for every current call site, since RN touch bubbling means tapping the label text hits the same `TouchableOpacity`).
- Repeated-row ambiguity: job list rows (`JobRow`, `mobile/app/(app)/index.tsx:40-70`) share structural markup — the `›` chevron and `StatusPill` text are identical across rows, so those specifically are useless as selectors, but the row's own insured-name text usually disambiguates the *row*.
- Status dropdown items in job detail (`STATUS_CONFIG` keys — `"active"/"completed"/"archived"`, uppercased) are visible text and fine.

**Where the fix is per-case coordinates-from-hierarchy vs. sprinkling `testID`:** given zero existing accessibility props, I'd lean toward a **small, targeted `accessibilityLabel` pass on icon-only controls** (the settings gear is the only one I found in the screens read this session) rather than coordinate-chasing — `accessibilityLabel` is cheap, improves real screen-reader accessibility as a side effect, and shows up as `a11y` in the hierarchy dump for free. Bounds-from-hierarchy positional selectors (`tapOn: { point: "..." }` or `below:`/`rightOf:`) are the pragmatic fallback for one-off icon buttons an agent hits rarely, without needing a code change. I did not exhaustively audit every screen (`rooms/new.tsx`, `rooms/[roomId].tsx`, `edit.tsx`, `settings.tsx`, `SelectItemSheet`, `LineItemSheet` were not read in full this session) — a human/agent should spot-check those before committing to "text selectors are enough everywhere."

## Q6 — Packaging for agents

**Recommendation: register the official `maestro mcp` server as a project-scoped MCP server, plus a thin slash command that teaches the workflow. Skip the community `mobile-mcp` project — it solves a problem Maestro's own MCP server already solves better for this specific tool.**

**(b) MCP server landscape, evaluated honestly:**
- `mobile-next/mobile-mcp` (community): real project, 5k+ GitHub stars, actively updated as of mid-2026, platform-agnostic (works via `idb`/`adb` directly, no Maestro dependency), supports accessibility-tree selectors with screenshot/coordinate fallback. Legitimate option *if you didn't already have Maestro in the picture*.
- **`maestro mcp`** (official, ships in the CLI itself — `maestro-cli/src/main/java/maestro/cli/mcp/`): purpose-built for this exact "agent explores and writes flows" use case. Concretely stronger for this repo because:
  - Tools map directly onto the loop: `list_devices` → `inspect_screen` → `run` (`{ device_id, yaml: "..." }` inline preferred), plus `take_screenshot` and a `cheat_sheet` tool that fetches live Maestro syntax docs on demand (`CheatSheetTool.kt`) instead of the agent guessing YAML shape from memory.
  - `inspect_screen`'s tool description bakes in the specific failure mode this task called out ("navigation wiring goes untested," implicitly "agent hallucinates button text from a screenshot") — see [Q2](#q2--reading-the-screen).
  - Session reuse (`McpMaestroSessionManager`) means the agent doesn't pay driver-install cost per tool call — see [Q1](#q1--ad-hoc-driving-mechanics).
  - It's already the vendor's answer to "how do I let an LLM drive Maestro" — `McpCommand.kt`'s own description: *"exposing Maestro device and automation commands as Model Context Protocol (MCP) tools over STDIO for LLM agents."*
  - Caveat: it's a relatively new surface within Maestro (evidenced by the dedicated eval suite in `maestro-cli/src/test/mcp/`, and `maestro studio` — the older interactive tool — being explicitly deprecated in favor of a separate desktop app per `StudioCommand.kt`, suggesting active churn in this part of the product). Pin a Maestro version once adopted rather than tracking `latest`.

**(a) Project skill/command sketch** — following the existing `.claude/commands/*.md` pattern (`reload-sim.md`, `verify-ui.md`):

```markdown
# .claude/commands/drive-ui.md (sketch — not created by this investigation)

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
  connected, tell the user to add it — see `.mcp.json`.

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

No `testID`/`accessibilityLabel` exist anywhere in `mobile/` yet. Icon-only
controls (e.g. the settings gear on the jobs list, `Checkbox` squares) have
no text selector — use `inspect_screen` bounds and a positional selector, or
flag to the user that the control needs an `accessibilityLabel`.
```

**(c) npm scripts** — thin, optional convenience only if the MCP route isn't wired up (e.g. CI or a non-Claude-Code context): a `mobile/package.json` script like `"maestro": "maestro"` adds nothing over calling the CLI directly and isn't needed once the MCP server is registered — I'd skip this and rely on the MCP tools plus ad-hoc `maestro test some.yaml` from a terminal for humans.

**Concrete `.mcp.json` sketch** (project root, not created by this investigation):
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
(`--no-viewer` skips the local HTTP viewer UI, which isn't useful in a headless/agent context; drop the flag if a human wants to watch the live viewer in a browser alongside the agent.)

## Q7 — Coexistence with the screenshot workflow

**Boundary: Maestro is for "does the interaction work"; `npm run screenshot` stays the design-comparison tool. Don't merge them by default.**

- Reach for **Maestro** when the question is behavioral: does this button navigate correctly, does this form submit, does this list scroll, does this checkbox toggle — anything the existing `verify-ui` skill's deep-link-and-capture approach structurally cannot exercise (per the task's own example: a screen renders fine via deep link but the button meant to reach it doesn't work).
- Reach for **`npm run screenshot`** when the question is visual: does this screen match `mobile/designs/*.png` at the pixel/layout/typography/spacing level. That workflow's value is precisely that it's deterministic and ID-resolved from Postgres (`mobile/scripts/screenshot.mjs:resolveIds()`) — a known route, a known wait time, a full-resolution `simctl io booted screenshot`.
- **Should Maestro flows end with `takeScreenshot`?** Not as a default. Maestro's own `takeScreenshot` command exists mainly to produce artifacts for Maestro's own test report/gallery, not to feed the `verify-ui` skill's `designs/` comparison — different output location, different purpose, and the `verify-ui` skill already has its comparison logic wired to `mobile/screenshots/<screen-key>.png` via `npm run screenshot`. It's fine as a cheap optional sanity-check *within* a Maestro flow (confirms the flow ended where expected without switching tools), but the authoritative design-compare screenshot should still go through `npm run screenshot <screen> --reload` afterward.
- Net effect on the current pain points: navigation-wiring regressions (the motivating example) get caught by Maestro's `tapOn` + hierarchy assertions; the flaky-osascript/focus-stealing problem for the human developer, which is a `mobile/scripts/screenshot.mjs`-specific issue, isn't fixed by adding Maestro on the side — it's fixed by *not* using that script for anything Maestro can now do interactively, keeping the osascript path reserved for the final visual snapshot.

## Open questions needing a human decision

1. **Actually run it.** Nothing in this report was clocked against a live simulator. Before adopting: on a Mac, run `maestro mcp` against the booted Reclaim dev-client build, do a 5-step `inspect_screen`/`run` loop against the jobs list → job detail → edit flow, and confirm (a) real per-call latency is acceptable, (b) the Simulator window genuinely doesn't steal focus while typing in an editor, (c) the hierarchy dump for this app's actual NativeWind-styled components looks like what this report predicted from source (RN class names, `a11y` from any accessibility props, etc.).
2. **Add a handful of `accessibilityLabel`s to icon-only controls?** Zero exist today. This is a genuine (small) app-code change with UX-accessibility upside beyond just helping Maestro — worth a short separate task if the human agrees, rather than bundling it into this investigation.
3. **Pin a Maestro CLI version** once adopted — the MCP surface is newer/actively evolving (Studio was just deprecated in favor of a separate desktop app), so `maestro mcp` behavior could shift under an unpinned install.
4. **Where does `.mcp.json` live and is it checked in?** If checked in, every contributor's Claude Code session gets the `maestro` MCP server for free, but it also means `maestro` must be on `PATH` for anyone opening this repo — worth deciding whether that's a documented onboarding step (README/CLAUDE.md) or left project-scoped opt-in.
