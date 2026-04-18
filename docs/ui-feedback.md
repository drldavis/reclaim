# UI Feedback — Mobile App

Captured from simulator screenshots, April 2026.

---

## Critical Bugs

### 1. Unmatched Route crash on launch
**Screen:** First screenshot (Unmatched Route error)

The route `exp://192.168.86.247:8081/--/` hits no registered Expo Router path. The `/--/` segment typically appears when a deep-link redirect resolves to the app root but no `index` file exists at that level, or when a programmatic `router.replace()` sends the user to an invalid path. Separately, the red badge shows "Exception in HostFunction: <unknown>" — a JS runtime crash that may be the root cause.

**Fix:** Trace what triggers navigation to `/--/`. Check for any `router.replace('/')` or similar calls that fire before the auth layout resolves. Add an `+not-found.tsx` guard if not already present, but more importantly find what's routing there in the first place.

---

## Jobs List Screen

### 2. "(No name)" job entry is allowed
Job name is not enforced as required at creation, leaving orphaned entries with no name. The "(No name)" fallback text is functional but signals a validation gap.

- **Fix:** Require name at job creation (disable submit or show inline error). At minimum, display "(No name)" in italics/muted style so it reads as a placeholder, not real data.

### 3. Inconsistent row subtitles
The "Test Name" row shows "Test Address" as a subtitle. The "(No name)" row shows nothing — no subtitle row at all. The height/layout shifts between rows.

- **Fix:** Always render the subtitle slot. Show the address if present, a muted "—" or "No address" if absent.

### 4. No delete affordance
No swipe-to-delete or long-press menu on job rows. Users have no way to remove jobs from the list.

- **Fix:** Add swipe-to-delete with a confirmation alert before permanent deletion.

---

## Job Detail Screen

### 5. "Edit job details" as inline link
Using an orange inline hyperlink in the body of the screen is unconventional on iOS. It sits in the middle of the content hierarchy and draws the eye away from the rooms list.

- **Fix:** Move to a trailing nav bar button ("Edit") or a kebab/ellipsis menu. This is the iOS pattern users expect.

### 6. "ROOMS" section header shows when list is empty
The section header renders above the empty state, adding visual noise. When there are no rooms, the header serves no purpose.

- **Fix:** Hide the "ROOMS" header when the list is empty. Show it only once rooms exist.

### 7. "No items" room subtitle reads as an error
"No items" on a room row feels like something went wrong. Zero-item rooms are a valid state (user created the room and plans to add items later).

- **Fix:** Use "0 items" or omit the subtitle entirely for empty rooms. Reserve "No items" language for explicit error states.

### 8. No job-level summary
The detail screen shows no aggregate info — total rooms, total line items, or estimated scope. The screen is mostly empty space.

- **Fix (post-MVP):** Add a summary bar or badge counts once data exists.

---

## Edit Job / New Job Forms

### 9. Date fields are free-text YYYY-MM-DD inputs
Users are expected to type ISO-format dates by hand. This will cause input errors, inconsistent formatting, and frustration.

- **Fix:** Replace with a native date picker (DateTimePicker from `@react-native-community/datetimepicker` or equivalent). Show the formatted date in the field, open the picker on tap.

### 10. No required field indicators
No asterisks, no helper text, and no disabled submit state when required fields are empty. At minimum, job name should be required.

- **Fix:** Mark required fields visually. Disable or validate the Save button if required fields are missing.

### 11. No inline validation feedback
Submitting an incomplete form doesn't visibly highlight which fields failed. (May not be triggered in these screenshots, but the form fields show no error state styling.)

- **Fix:** On submit failure, scroll to and highlight the first invalid field with a red border and inline error message.

### 12. Save/Cancel are buried at the bottom after many empty fields
On a long form, a user has to scroll past INSURANCE and ADJUSTER fields — which they may never fill in — just to save. This is a poor experience especially for the common case of quick job creation.

- **Fix options:**
  - Add a sticky Save button at the bottom of the screen (pinned above the keyboard).
  - Move Save/Cancel to the navigation bar.
  - Collapse INSURANCE and ADJUSTER into an expandable "Additional Info" section, keeping the form shorter.

---

## Add Room Screen

### 13. "No items selected" label is redundant
The "+ Add Items" button already implies no items are selected. The label adds clutter without information value.

- **Fix:** Remove the label. Once items are selected, replace the button with a summary ("3 items selected — Edit") or a tag list of selected items.

### 14. "Confirm" is an ambiguous CTA
"Confirm" doesn't describe what is being confirmed. It reads like a dialog dismiss rather than a create action.

- **Fix:** Use "Save Room" or "Create Room".

### 15. No validation for empty room name
Tapping Confirm with no name entered should fail gracefully with an error.

- **Fix:** Show inline validation ("Room name is required") when submit is attempted with an empty name field.

---

## Item Picker (Catalog Modal)

### 16. No modal title / room context
The picker sheet has no header identifying which room items are being added to. A user who opens the picker and gets distracted has no context.

- **Fix:** Add a title like "Add Items — Kitchen" to the sheet header.

### 17. No selected count near Done button
There's no feedback on how many items are currently selected. The Done button gives no confirmation of state.

- **Fix:** Show a count badge or inline label: "Done (3 selected)".

### 18. Checkboxes are small and low-contrast
The checkboxes are very small against the dark background and hard to see when unchecked.

- **Fix:** Increase checkbox hit area to at least 44×44pt. Use a more visible unchecked border (higher contrast). Consider using a custom checkbox component that matches the app's orange accent.

### 19. JOB-LEVEL ITEMS section appears in a room-item picker with no explanation
A user adding items to a specific room sees "JOB-LEVEL ITEMS" with no explanation of what that means or why those items appear in a room picker.

- **Fix:** Add a brief section description: "These items apply to the entire job, not a specific room." Consider placing them behind a separate section or making the picker context-aware.

### 20. No unit explanations for SF / LF / # suffixes
Item names include "– SF", "– LF", and "#" with no explanation. Users unfamiliar with restoration industry terminology won't know what these mean.

- **Fix (post-MVP):** Add a glossary tooltip or expand abbreviations on first use. At minimum, a legend at the top of the picker: "SF = Square Feet, LF = Linear Feet, # = Count".

---

## Room View Screen

### 21. Dead-end screen — no action available on empty room
**This is the most significant UX gap.** A user navigates into a room and sees "No items" but there is no "+ Add Items" button or any CTA visible. The screen is a dead end. The user has to back out and use the Add Room flow to add items, which is not discoverable.

- **Fix:** Add a prominent "+ Add Items" button to the room view screen, both when the room is empty and when it has items. This is the primary action on this screen.

### 22. No way to edit or rename a room
The room view shows the room name but provides no way to rename it or access any edit controls.

- **Fix:** Add a trailing nav bar button (pencil icon or "Edit") that allows renaming and removing the room.

### 23. Room view shows no quantity information
Even when items exist, the room view presumably lists them without quantities. Users need to be able to set and adjust quantities per item.

- **Fix:** Show item name + quantity (e.g., "Tear Out Carpet – SF  |  450") with an inline quantity editor (stepper or tap-to-edit field).

---

## General / Cross-Cutting

### 24. Dark background with very low contrast secondary text
Throughout the app, secondary text (addresses, subtitles, section headers) is dark gray on dark navy. In low-light conditions this will be difficult to read.

- **Fix:** Increase contrast for secondary text. WCAG AA requires 4.5:1 for normal text. The current ratio appears below that threshold.

### 25. Section headers (ROOMS, INSURED, DATES, etc.) are very small and hard to scan
Uppercase tiny label text is a common design pattern but becomes problematic when used for primary navigation cues on a dark background.

- **Fix:** Slightly increase font size (12px → 13px) and letter-spacing, or add a subtle left accent bar to make sections easier to visually parse.

### 26. No loading states documented
None of the screenshots show loading spinners or skeleton states. If API calls are slow (poor cell connection on a job site), users will see blank screens.

- **Fix:** Ensure every data-dependent screen has a loading skeleton or spinner, and an explicit error state with retry.
