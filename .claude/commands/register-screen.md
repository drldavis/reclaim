# register-screen

Use this skill when a new screen or route is added to the mobile app to keep the screenshot config current.

## When to invoke

Invoke this skill automatically after creating a new file under `mobile/app/` that introduces a navigable route. Do not wait for the user to ask.

## What to do

### 1. Determine the screen key

Choose a short kebab-case key that describes the screen (e.g. `invoice-detail`, `settings`). This key becomes the filename for both screenshots and design references.

### 2. Determine the deep link URL

Expo Router maps file paths to deep links using the `reclaim://` scheme. Examples:
- `app/(app)/settings.tsx` → `reclaim:///settings`
- `app/(app)/jobs/[id]/invoices/[invoiceId].tsx` → `reclaim:///jobs/${ids.jobId}/invoices/${ids.invoiceId}`

### 3. Choose the wait time

| Category | Value | Use when |
|---|---|---|
| `WAIT.static` | 1500ms | No data fetching (forms, static content) |
| `WAIT.data` | 2500ms | Single data fetch |
| `WAIT.deep` | 3000ms | Multiple fetches or nested data |

### 4. Update `mobile/scripts/screenshot.config.mjs`

Add an entry to the `SCREENS` object:
```js
'<key>': {
  url: (ids) => `reclaim:///<path>`,
  wait: WAIT.<category>,
  needsJob: <true|false>,   // true if the URL requires a job ID
  needsRoom: <true|false>,  // true if the URL requires a room ID
},
```

If the screen requires IDs beyond `jobId` and `roomId`, you will also need to update `resolveIds()` in `mobile/scripts/screenshot.mjs` to resolve those IDs from Postgres.

### 5. Add to a flow if appropriate

If the new screen is part of a user journey already represented in `FLOWS`, add it to that flow. If it starts a new journey, add a new flow entry.

### 6. Add a design reference image

Place the design image for the new screen at:
```
mobile/designs/<key>.png
```
If you do not have the design image, note it to the user so they can add it before running verification.

### 7. Update CLAUDE.md

Add the new screen key to the **Screens** list in the Screenshot Verification section of `CLAUDE.md`.
