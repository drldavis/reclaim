---
name: drive-ui
description: Use Maestro CLI to navigate or perform one focused action in the running Reclaim iOS app. Use when a deep link or static screenshot cannot reach the required state; orchestrate scenarios in the agent, not in Maestro suites.
---

# Drive The iOS UI With Maestro

Use Maestro as a library of focused navigation and action workflows. The agent
chooses the sequence and verifies the result; do not build or run broad CRUD or
screen-state suites unless the user explicitly asks for regression testing.

## Start Here

1. Read `mobile/.env.development` for `SIMULATOR_UDID` and `RCT_METRO_PORT`.
2. Ensure this worktree's API (`make ai-dev`) and Metro (`npm run ai-start` in
   `mobile/`) are running, and the app is connected to that Metro port.
3. Always pass `--device <SIMULATOR_UDID>` to Maestro and `simctl`. Never use
   `booted`.
4. Use a feature workflow from `mobile/maestro/<feature>/` when its documented
   starting screen matches the current screen. Provide its required environment
   variables with `-e NAME=value`.
5. Verify only the behavior under change. Use a final `simctl` screenshot for
   visual work; read it after capture.

```sh
maestro --device <UDID> test -e LOCATION="Affected Area" \
  -e RELATIVE_HUMIDITY=56 -e TEMPERATURE=-72.5 -e GPP=48 \
  maestro/humidity-readings/fill-humidity-reading.yaml
```

## Workflow Rules

- A YAML file performs one named navigation or UI action. Its comments state
  the required starting screen and any environment variables.
- Do not create jobs or other fixtures in ordinary workflows. Reuse an
  explicitly prepared fixture and clean up only when asked.
- Keep waits that synchronize an action with its destination. Assertions that
  exist only to test a scenario belong outside these workflows.
- Run one focused workflow at a time. Inspect hierarchy or screenshots only
  when a selector is unknown, an action fails, or visual verification matters.
- Do not pass `clearState: true`; it signs out the Clerk session.

## Static Screens

For a static reachable screen, use a deep link and capture directly:

```sh
xcrun simctl openurl <UDID> "reclaim:///jobs/<id>/rooms/<roomId>"
xcrun simctl io <UDID> screenshot /tmp/reclaim-screen.png
```

## Troubleshooting

Read `reference.md` only for selector, keyboard, picker, stale-bundle, or
accessibility troubleshooting.
