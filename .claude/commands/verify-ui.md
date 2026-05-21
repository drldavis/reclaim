# verify-ui

Use this skill after making any UI changes to the mobile app to verify the result matches the design.

## When to invoke

Invoke this skill automatically after completing any change to files under `mobile/app/` or `mobile/components/`. Do not wait for the user to ask.

## Workflow

For each screen affected by your changes:

1. **Take a screenshot**
   ```bash
   cd mobile && npm run screenshot <screen-key> --reload
   ```
   The `--reload` flag opens the Expo dev menu (`Cmd+D`), selects Reload, and waits for the bundle to refresh before navigating. This ensures code changes made before this step are reflected in the screenshot.
   Screen keys are defined in `mobile/scripts/screenshot.config.mjs`. Dynamic screens (`job-detail`, `job-edit`, `room-new`, `room-detail`) auto-resolve IDs from Postgres — no flags needed unless you want a specific record.

2. **Read the screenshot**
   Use the Read tool on `mobile/screenshots/<screen-key>.png`.

3. **Read the design reference**
   Use the Read tool on `mobile/designs/<screen-key>.png`. If no design image exists for that screen, skip the comparison and note it.

4. **Compare and report**
   Identify any visual discrepancies between the screenshot and the design: layout, spacing, typography, colors, component states. Report what matches and what doesn't. If something differs, fix it and repeat from step 1.

## Prerequisites

Before running screenshots the following must be true:
- iOS simulator is running: `cd mobile && npm run ios`
- Simulator is signed in (one-time manual step — ask the user if unsure)
- Postgres is running for ID auto-resolution: `make docker-up` (from repo root)
- Backend API is running for data screens: `make dev` (from repo root)

If a prerequisite is not met, tell the user what's missing rather than silently producing a blank or loading-state screenshot.

## Interpreting results

- **Signed-out redirect** — if the screenshot shows the sign-in screen instead of the target, the simulator session has expired. Ask the user to sign in again.
- **Loading spinner** — the backend API is not running. Ask the user to run `make dev`.
- **"Page not found"** — the deep link URL is malformed or the route does not exist yet. Check that the screen key and IDs are correct.
