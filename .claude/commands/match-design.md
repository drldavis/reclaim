# match-design

Brings a single mobile screen into visual alignment with its design reference. Takes a screen key as the argument (e.g., `sign-in`, `jobs`, `job-detail`).

## Prerequisites

Before running, verify:
- iOS simulator is running: `cd mobile && npm run ios`
- Simulator is signed in (ask user if unsure)
- For data screens: Postgres running (`make docker-up`) and API running (`make dev`)

## Workflow

### 1. Check design reference exists
If `mobile/designs/<screen-key>.png` does not exist, tell the user and stop.

### 2. Capture current state
```bash
cd mobile && npm run screenshot <screen-key>
```

### 3. Compare — catalog ALL discrepancies in one pass
Read both images side-by-side:
- `mobile/screenshots/<screen-key>.png` (current)
- `mobile/designs/<screen-key>.png` (target)

Check every category before writing any code:
- **Layout & positioning** — alignment, vertical position, flex distribution
- **Typography** — font size, weight, color, letter spacing
- **Spacing** — gaps between elements, margins, internal padding
- **Colors** — backgrounds, borders, text, fills
- **Border radius** — inputs, buttons, cards
- **Missing or extra elements** — anything present in one but not the other

### 4. Confirm with user
Present the discrepancy list and get confirmation before implementing. Note anything the user flags to ignore (e.g., design artifacts).

### 5. Implement all changes
Make all changes identified in step 3. Prefer targeted fixes — don't restructure working code to fix a spacing value.

### 6. Verify
Invoke the `verify-ui` skill using the Skill tool with the screen key as the argument. It handles re-screenshotting and iterating until the screen matches.
