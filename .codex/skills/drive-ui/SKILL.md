---
name: drive-ui
description: Interact with the running Reclaim iOS app through Maestro to verify navigation, forms, taps, scrolling, and UI state. Use for behavior that deep-link screenshot scripts cannot exercise; use deterministic screenshot scripts only for pixel comparison against design references.
---

# Drive The iOS UI With Maestro

Use the project-local `maestro` MCP server for interactive iOS simulator work. Use this skill when the app must actually perform an action, rather than only rendering a static screen.

## When To Use It

- Verify that a button or link navigates correctly.
- Fill forms, change line-item quantities, choose options, or submit bottom sheets.
- Scroll and verify resulting UI state.
- Capture an everyday verification screenshot after interacting with the app.

For a static capture of a single screen you can reach by deep link, Maestro is not required: `xcrun simctl openurl <UDID> "<url>"` then `xcrun simctl io <UDID> screenshot <path>.png`. Always pass the explicit UDID — with several worktree simulators booted, a capture aimed at `booted` or the frontmost window can grab another worktree's app.

## Prerequisites

- Start this worktree's Metro and API with `cd mobile && npm run ai-start` and `make ai-dev`.
- Use the dedicated simulator UDID from `mobile/.env.development` (`SIMULATOR_UDID`). Install the app with `npm run ai-build` if needed.
- Verify the dev client is connected to this worktree's `RCT_METRO_PORT`, also in `mobile/.env.development`. Confirm the matching Metro log reports `iOS Bundled`; do not trust a result from another worktree or port.
- The simulator must be signed in. Fresh worktree installs are signed out and have an empty worktree database; use the credentials in `AGENTS.md` and seed data as needed.
- The MCP server is configured in `.codex/config.toml`. If it is unavailable, use the CLI:

```bash
maestro --device <UDID> test flow.yaml
maestro --device <UDID> hierarchy
```

## Interaction Workflow

1. Choose the device first with Maestro's device-listing tool or `xcrun simctl list devices booted`. Always pass the device UDID explicitly.
2. Inspect the screen before acting. Use the Maestro hierarchy/inspection tool and copy `accessibilityText` values exactly. Never infer a control's text from a screenshot.
3. Perform one small interaction at a time. Re-inspect after every interaction that changes the screen. This is mandatory for forms, where chained actions can outrun keyboard animations.
4. Never use `clearState: true`; it signs out the Clerk session.
5. Prefer deep links to reach a starting state before interaction, for example `reclaim:///jobs/<id>`. Handle iOS's "Open in Reclaim?" confirmation. If the dev client opens its launcher instead, select the Metro server for this worktree's port.

## Maestro Flow Notes

- `tapOn: "text"` is a full-string, case-insensitive regex. Use `tapOn: ".*Add Room.*"` for partial text.
- Point coordinates must use integer percentages, such as `point: "50%,49%"`.
- Focus an input before `inputText`. The line-item quantity field is selectable through its `"-"` placeholder.
- When text occurs more than once, use a point tap for the intended control.
- Use `scroll`, `scrollUntilVisible`, and `back` for navigation. Consult Maestro's cheat-sheet/help tool rather than guessing unsupported YAML.

## Accessibility Requirements

React Native `Pressable` containers and `@gorhom/bottom-sheet` can collapse their children into a single inaccessible hierarchy node. If a screen hierarchy becomes one concatenated blob, set `accessible={false}` on the offending wrapper. This improves VoiceOver and does not alter pixels.

Icon-only controls must have an `accessibilityLabel`. Flag missing labels rather than relying on positional taps.

## Captures And Failures

Capture with `xcrun simctl io <UDID> screenshot <path>.png` (per-device and instant), then Read the file. Maestro's own screenshot works too, but simctl with an explicit UDID is the reliable default.

- Sign-in screen instead of the destination: the simulator session expired; sign in again.
- Stale result: reconnect the dev client to this worktree's Metro port and confirm a fresh `iOS Bundled` log entry.
- Loading spinner: start the API with `make ai-dev`.
- Page not found: verify the deep link route and identifiers.
