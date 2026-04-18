# UI Improvement Tasks

Generated from simulator screenshots reviewed April 2026. Each task references the corresponding issue number from `docs/ui-feedback.md`.

---

## Critical Bugs

### ~~Task 1 — Fix Unmatched Route Crash on Launch~~ ✅
**Issue:** #1 | **Priority:** Critical | **Status:** Done

The route `exp://192.168.86.247:8081/--/` hits no registered Expo Router path on launch, causing a hard crash. No root `index.tsx` exists, so deep-link resolution has no landing page. There is also no `+not-found.tsx` to catch unmatched routes.

**Root cause:** `(app)/_layout.tsx:9–15` redirects unauthenticated users to sign-in, but during initial load there is a transient state where auth is unresolved and no valid route exists for the app root. The `(auth)/` group has no `_layout.tsx`.

**Affected files:**
- `mobile/app/_layout.tsx:29` — `<Slot />` has no fallback
- `mobile/app/(app)/_layout.tsx:9–15` — auth redirect fires before loading state resolves
- `mobile/app/(auth)/sign-in.tsx` — parent group has no `_layout.tsx`
- Missing: `mobile/app/index.tsx`
- Missing: `mobile/app/(auth)/_layout.tsx`
- Missing: `mobile/app/+not-found.tsx`

**Implementation steps:**
1. Create `mobile/app/index.tsx` — reads `useAuth()`, returns `<Redirect href="/(app)" />` if signed in, `<Redirect href="/(auth)/sign-in" />` otherwise. Return `null` while `!isLoaded`.
2. Create `mobile/app/(auth)/_layout.tsx` — simple `<Stack screenOptions={{ headerShown: false }} />`.
3. Create `mobile/app/+not-found.tsx` — renders a "Page not found" screen with a link back to `/`.
4. Update `mobile/app/_layout.tsx:29` — wrap providers in a loading guard: if `!isLoaded`, return a centered `<ActivityIndicator />` before rendering `<Slot />`.
5. Simplify `mobile/app/(app)/_layout.tsx` — remove auth redirect logic; trust that root `index.tsx` handles routing. Keep only `<Stack screenOptions={...} />`.

---

## Jobs List Screen

### ~~Task 2 — Enforce Job Name as Required Field~~ ✅
**Issue:** #2 | **Priority:** High | **Status:** Done

No validation prevents submitting a job with an empty name. Jobs appear in the list with "(No name)" rendered in normal text, indistinguishable from real data.

**Root cause:** `useForm` in `new.tsx` and `edit.tsx` has no validation rules on `insuredName`. The submit handler converts empty strings to `null` via `values.insuredName || null`. The list and detail screens render "(No name)" with the same style as real names.

**Affected files:**
- `mobile/app/(app)/jobs/new.tsx:27–45` (useForm setup), `248–250` (submit button)
- `mobile/app/(app)/jobs/[id]/edit.tsx:31–50` (useForm setup), `269–271` (submit button)
- `mobile/app/(app)/index.tsx:34` (list renders `item.insured_name ?? '(No name)'` unstyled)
- `mobile/app/(app)/jobs/[id]/index.tsx:33,41` (detail header same fallback)

**Implementation steps:**
1. In `new.tsx` and `edit.tsx`, add `rules={{ required: 'Job name is required' }}` to the `insuredName` Controller. Destructure `errors` from `formState`.
2. Pass `error={errors.insuredName?.message}` to the Name `<Input>` in both forms.
3. Disable submit button when form is invalid: destructure `isValid` from `formState`, set `disabled={!isValid || isSubmitting}` on the button.
4. In `index.tsx:34`, style the fallback as muted italic: apply `text-muted-foreground italic` when `item.insured_name` is null.
5. In `jobs/[id]/index.tsx:33,41`, apply same italic/muted style to `(No name)` in the nav title and header.

---

### ~~Task 3 — Fix Inconsistent Job Row Subtitle Layout~~ ✅
**Issue:** #3 | **Priority:** Medium | **Status:** Done

Job rows with no address skip the subtitle row entirely, causing layout height shifts between rows.

**Root cause:** `mobile/components/ui/list-item.tsx:22–24` conditionally renders `{subtitle ? <Text>...</Text> : null}`. When `index.tsx:35` passes `subtitle={item.property_address ?? undefined}`, null addresses produce no subtitle element and a shorter row.

**Affected files:**
- `mobile/components/ui/list-item.tsx:22–24`
- `mobile/app/(app)/index.tsx:35`

**Implementation steps:**
1. In `list-item.tsx:22–24`, replace the conditional with an always-rendered subtitle that falls back to a placeholder:
   ```tsx
   <Text className="text-sm text-muted-foreground mt-0.5">
     {subtitle ?? '—'}
   </Text>
   ```
   This ensures uniform row height regardless of whether an address is set.

---

### ~~Task 4 — Add Swipe-to-Delete on Job Rows~~ ✅
**Issue:** #4 | **Priority:** High | **Status:** Done

No delete affordance exists on job rows. Users cannot remove jobs from the list.

**Root cause:** Job rows are plain `ListItem` wrappers with no gesture handling. No delete mutation hook exists. `react-native-gesture-handler@~2.28.0` and `react-native-reanimated@~4.1.1` are already installed.

**Affected files:**
- `mobile/app/(app)/index.tsx:29–43` — FlatList renderItem
- `mobile/components/ui/list-item.tsx` — no gesture support
- `mobile/lib/hooks/useJobsList.ts` — missing delete mutation
- `mobile/lib/api.ts:51–55` — `del()` method already exists

**Implementation steps:**
1. Create `mobile/lib/hooks/useDeleteJob.ts` — `useMutation` calling `api.del('/jobs/${jobId}')`, on success invalidates `['jobs']` query key.
2. Create `mobile/components/SwipeableJobRow.tsx` — wraps a `ListItem` with `PanGestureHandler` and Reanimated. Swipe left reveals a red Delete button. Accepts `onDeletePress` callback.
3. In `index.tsx`, replace `ListItem` renderItem with `SwipeableJobRow`. Add a `handleDeleteJob(jobId, jobName)` handler that shows `Alert.alert` with Cancel/Delete options, then calls `deleteJob(jobId)` on confirm.
4. Show error alert in mutation `onError` callback.

---

## Job Detail Screen

### ~~Task 5 — Move "Edit Job Details" to Nav Bar Button~~ ✅
**Issue:** #5 | **Priority:** Medium | **Status:** Done

"Edit job details" renders as an inline orange text link in the body of the job detail screen, violating iOS navigation patterns.

**Root cause:** `mobile/app/(app)/jobs/[id]/index.tsx:49–54` renders a `<Text onPress={...}>` inside `ListHeaderComponent`. The `Stack.Screen` at line 33 has no `headerRight`.

**Affected files:**
- `mobile/app/(app)/jobs/[id]/index.tsx:33` (Stack.Screen), `49–54` (inline link)

**Implementation steps:**
1. Delete lines 49–54 (the inline `<Text>` edit link).
2. Update `Stack.Screen` options at line 33:
   ```tsx
   <Stack.Screen
     options={{
       title: job.insured_name ?? '(No name)',
       headerRight: () => (
         <Pressable onPress={() => router.push(`/jobs/${id}/edit`)} hitSlop={8} className="pr-4">
           <Text className="text-primary font-semibold">Edit</Text>
         </Pressable>
       ),
     }}
   />
   ```
3. Import `Pressable` from `react-native` if not already imported.

---

### ~~Task 6 — Hide "ROOMS" Header When Room List Is Empty~~ ✅
**Issue:** #6 | **Priority:** Low | **Status:** Done

The "ROOMS" section header renders unconditionally above the empty state, adding visual noise when no rooms exist.

**Root cause:** `mobile/app/(app)/jobs/[id]/index.tsx:56–58` renders the header as a hardcoded element inside `ListHeaderComponent` with no conditional check on `job.rooms.length`.

**Affected files:**
- `mobile/app/(app)/jobs/[id]/index.tsx:56–58`

**Implementation steps:**
1. Wrap the header `<Text>` in a conditional:
   ```tsx
   {job.rooms.length > 0 ? (
     <Text className="text-xs font-semibold text-hint uppercase tracking-widest px-4 py-3">
       Rooms
     </Text>
   ) : null}
   ```

---

### Task 7 — Change "No items" Room Subtitle to "0 items"
**Issue:** #7 | **Priority:** Low

Room rows in the job detail list show "No items" for zero-item rooms, which reads as an error state rather than a valid empty state.

**Root cause:** `mobile/app/(app)/jobs/[id]/index.tsx:63` — `const subtitle = count === 0 ? 'No items' : ...`. The `useJobLineItemSummary` hook correctly returns a count of 0; the display string just needs to change.

**Affected files:**
- `mobile/app/(app)/jobs/[id]/index.tsx:63`

**Implementation steps:**
1. Change line 63 from:
   ```ts
   const subtitle = count === 0 ? 'No items' : `${count} item${count !== 1 ? 's' : ''}`;
   ```
   To:
   ```ts
   const subtitle = `${count} item${count !== 1 ? 's' : ''}`;
   ```

---

### Task 8 — Add Job-Level Summary Bar to Detail Screen *(Post-MVP)*
**Issue:** #8 | **Priority:** Post-MVP

The job detail screen shows no aggregate info (room count, item count). The data is already available from existing queries.

**Root cause:** `useJobDetail` returns `job.rooms[]` and `useJobLineItemSummary` returns per-room item counts. Neither is aggregated for display.

**Affected files:**
- `mobile/app/(app)/jobs/[id]/index.tsx:5,11,37–48`
- `mobile/lib/hooks/useJobLineItemSummary.ts:28–31`

**Implementation steps:**
1. In `useJobLineItemSummary.ts`, add `totalLineItems: (query.data ?? []).length` to the return object.
2. In `index.tsx`, destructure `totalLineItems` from `useJobLineItemSummary`. After line 48 in `ListHeaderComponent`, insert a badge row:
   ```tsx
   <View className="flex-row gap-2 mt-3">
     <Badge variant="secondary">{job.rooms.length} Room{job.rooms.length !== 1 ? 's' : ''}</Badge>
     <Badge variant="secondary">{totalLineItems} Item{totalLineItems !== 1 ? 's' : ''}</Badge>
   </View>
   ```

---

## Edit Job / New Job Forms

### Task 9 — Replace Free-Text Date Inputs with Native Date Picker
**Issue:** #9 | **Priority:** High

Date fields in job forms accept raw ISO string text (`YYYY-MM-DD`), causing input errors and poor UX on mobile.

**Root cause:** `new.tsx:144–170` and `edit.tsx:166–191` render `<Input>` with `placeholder="YYYY-MM-DD"`. `@react-native-community/datetimepicker` is not installed.

**Affected files:**
- `mobile/app/(app)/jobs/new.tsx:144–170`
- `mobile/app/(app)/jobs/[id]/edit.tsx:166–191`
- `mobile/package.json` — needs new dependency
- `mobile/components/ui/date-input.tsx` — needs to be created

**Implementation steps:**
1. Run `npx expo install @react-native-community/datetimepicker`.
2. Create `mobile/components/ui/date-input.tsx`:
   - Props: `{ label?, value: string, onChange: (date: string) => void, onBlur?, error?, disabled? }`
   - State: `const [showPicker, setShowPicker] = useState(false)`
   - Display formatted date (e.g., "April 15, 2026") in a non-editable `<Input>` wrapped in a `<Pressable>`.
   - On press, set `showPicker = true`. Render `<DateTimePicker mode="date" display="spinner" onChange={...} />` when visible.
   - Convert selected `Date` to ISO string (`date.toISOString().split('T')[0]`) before calling `onChange`.
3. In `new.tsx:144–170` and `edit.tsx:166–191`, replace the `dateOfLoss` and `dateStarted` `<Input>` Controllers with `<DateInput>` Controllers.
4. Export `DateInput` from `mobile/components/ui/index.ts`.

---

### Task 10 — Add Required Field Indicators and Disable Save When Invalid
**Issue:** #10 | **Priority:** High

No asterisks, helper text, or disabled-state submit button when required fields (at minimum, job name) are empty.

**Root cause:** `new.tsx:27–45` and `edit.tsx:31–50` initialize `useForm` with `defaultValues` only — no validation rules. The Input component at `mobile/components/ui/input.tsx:6–10` already supports an `error` prop and a `required` prop is easy to add.

**Affected files:**
- `mobile/app/(app)/jobs/new.tsx:27–45,85–96,248–250`
- `mobile/app/(app)/jobs/[id]/edit.tsx:31–50,108–119,269–271`
- `mobile/components/ui/input.tsx:6–10,28–30`

**Implementation steps:**
1. In `input.tsx`, add `required?: boolean` to `InputProps`. In the label render (line 28–30), append `<Text className="text-destructive"> *</Text>` when `required` is true.
2. In both form files, destructure `isValid` from `formState`. Add `rules={{ required: 'Job name is required' }}` to the `insuredName` Controller.
3. Pass `required={true}` and `error={errors.insuredName?.message}` to the Name `<Input>`.
4. Set `disabled={!isValid || isSubmitting}` on the submit button.

---

### Task 11 — Show Inline Validation Errors on Form Submit
**Issue:** #11 | **Priority:** High

Submitting with invalid fields shows no error highlighting — no red borders, no inline messages, no scroll-to-error.

**Root cause:** React Hook Form's `formState.errors` is never destructured or passed to field components. The Input component (`input.tsx:6–10,18,42–44`) already renders a red border and error text when given an `error` prop.

**Affected files:**
- `mobile/app/(app)/jobs/new.tsx:27–45,85–246`
- `mobile/app/(app)/jobs/[id]/edit.tsx:31–50,108–267`

**Implementation steps:**
1. Destructure `errors` from `formState` in both files.
2. For each Controller, extract `fieldState: { error }` from the render prop and pass `error={error?.message}` to the `<Input>`.
3. To scroll to the first error on submit failure, attach a `ScrollView` ref. Use `react-hook-form`'s `handleSubmit` error callback to find the first field with an error and call `scrollViewRef.current.scrollTo(...)`.
4. The `mode: 'onSubmit'` default in `useForm` is appropriate — errors appear on submit, clear on correction.

---

### Task 12 — Move Save/Cancel Buttons to Navigation Bar
**Issue:** #12 | **Priority:** Medium

Save and Cancel are buried after 11 form fields. Users must scroll past optional INSURANCE and ADJUSTER sections to reach them.

**Root cause:** Both `new.tsx:248–254` and `edit.tsx:269–274` place action buttons as the last children of `<ScrollView>`. `Stack.Screen` options at `new.tsx:70` and `edit.tsx:97` have no `headerRight`.

**Affected files:**
- `mobile/app/(app)/jobs/new.tsx:70,248–254,77`
- `mobile/app/(app)/jobs/[id]/edit.tsx:97,269–274,102`

**Implementation steps:**
1. In both files, update `Stack.Screen` to add `headerRight`:
   ```tsx
   headerRight: () => (
     <Pressable onPress={handleSubmit(onSubmit)} disabled={isSubmitting} className="pr-4">
       <Text className="text-primary font-semibold">{isSubmitting ? 'Saving…' : 'Save'}</Text>
     </Pressable>
   ),
   ```
2. Delete the Save and Cancel `<Button>` elements from inside `<ScrollView>` (lines 248–254 in new.tsx, 269–274 in edit.tsx).
3. Reduce `ScrollView` bottom padding (`paddingBottom: 48` → `16` in new.tsx line 77; `pb-12` → `pb-4` in edit.tsx line 102).
4. For Cancel: the system back button already navigates away. If an explicit Cancel button is wanted, add `headerLeft` with a text button calling `router.back()`.

---

## Add Room Screen

### Task 13 — Remove Redundant "No items selected" Label
**Issue:** #13 | **Priority:** Low

The label "No items selected" appears above the "+ Add Items" button when no items are selected, redundantly stating what the button already implies.

**Root cause:** `mobile/app/(app)/jobs/[id]/rooms/new.tsx:89` renders the label conditionally when `selectedItems.length === 0`. When items are selected (lines 91–95), only raw item names are shown with no count summary.

**Affected files:**
- `mobile/app/(app)/jobs/[id]/rooms/new.tsx:85–99`

**Implementation steps:**
1. Delete line 89 (`"No items selected"` text).
2. When items are selected, replace the bullet list with a count + list:
   ```tsx
   {selectedItems.length > 0 ? (
     <>
       <Text className="text-sm font-semibold text-foreground mb-2">
         {selectedItems.length} item{selectedItems.length !== 1 ? 's' : ''} selected
       </Text>
       {selectedItems.map((name) => (
         <Text key={name} className="text-sm text-foreground mb-1">• {name}</Text>
       ))}
     </>
   ) : null}
   ```
3. Change the button text conditionally:
   ```tsx
   <Button variant="outline" onPress={() => setSheetVisible(true)} className="mt-2">
     {selectedItems.length > 0 ? '+ Edit Items' : '+ Add Items'}
   </Button>
   ```

---

### Task 14 — Rename "Confirm" Button to "Create Room"
**Issue:** #14 | **Priority:** Low

The primary CTA on the Add Room screen says "Confirm", which reads as a dialog dismiss rather than a creation action.

**Root cause:** `mobile/app/(app)/jobs/[id]/rooms/new.tsx:104` has `<Button ...>Confirm</Button>`.

**Affected files:**
- `mobile/app/(app)/jobs/[id]/rooms/new.tsx:104`

**Implementation steps:**
1. Change line 104 from `Confirm` to `Create Room`.

---

### Task 15 — Show Inline Validation Error for Empty Room Name
**Issue:** #15 | **Priority:** Medium

Tapping Create Room with no name entered silently fails — no error is shown.

**Root cause:** `mobile/app/(app)/jobs/[id]/rooms/new.tsx:31–32` has an early `if (!values.roomName.trim()) return;` inside `onConfirm`. This bypasses React Hook Form's validation pipeline, so `errors.roomName` is never populated and the Input's error prop (line 77, `error={errors.roomName?.message}`) never triggers. The validation rule (`required: 'Room name is required'` at line 70) is correct and the Input component already renders the error — the early return is the only blocker.

**Affected files:**
- `mobile/app/(app)/jobs/[id]/rooms/new.tsx:32`

**Implementation steps:**
1. Delete line 32 (`if (!values.roomName.trim()) return;`). React Hook Form's `handleSubmit` (line 103) already runs the validation rule at line 70 and prevents `onConfirm` from executing if validation fails, so this guard is redundant and counterproductive.

---

## Item Picker (Catalog Modal)

### Task 16 — Add Contextual Title to Item Picker Modal
**Issue:** #16 | **Priority:** Medium

The picker sheet has the hardcoded title "Select Items" with no indication of which room items are being added to.

**Root cause:** `mobile/components/SelectItemSheet.tsx:52` renders `<Text>Select Items</Text>`. The component doesn't receive a `roomName` prop. The room name is available in the parent component's form state.

**Affected files:**
- `mobile/components/SelectItemSheet.tsx:6–11,20–25,52`
- `mobile/app/(app)/jobs/[id]/rooms/new.tsx:29,112–121`

**Implementation steps:**
1. In `SelectItemSheet.tsx`, add `roomName?: string` to the props type and destructure it.
2. Change line 52 to: `{roomName ? `Add Items — ${roomName}` : 'Select Items'}`.
3. In `rooms/new.tsx`, add `const roomName = useWatch({ control, name: 'roomName' });` (React Hook Form's `useWatch`). Pass `roomName={roomName}` to `<SelectItemSheet>`.

---

### Task 17 — Show Selected Count on Done Button in Picker
**Issue:** #17 | **Priority:** Low

The "Done" button in the item picker gives no feedback on how many items are selected.

**Root cause:** `mobile/components/SelectItemSheet.tsx:53` renders `<Button variant="ghost" onPress={onClose}>Done</Button>`. `selectedItems` is already available as a prop.

**Affected files:**
- `mobile/components/SelectItemSheet.tsx:53`

**Implementation steps:**
1. Change line 53 to:
   ```tsx
   <Button variant="ghost" onPress={onClose}>
     Done{selectedItems.length > 0 ? ` (${selectedItems.length} selected)` : ''}
   </Button>
   ```

---

### Task 18 — Increase Checkbox Size and Contrast in Item Picker
**Issue:** #18 | **Priority:** Medium

Checkboxes in the item picker are 20×20pt (below Apple HIG's 44pt minimum) with a low-contrast unchecked border (#374151 on #0F172A ≈ 2.5:1).

**Root cause:** `mobile/components/ui/checkbox.tsx:19` uses `w-5 h-5`. Unchecked border is `border-border` which maps to `#374151` — insufficient contrast against dark backgrounds.

**Affected files:**
- `mobile/components/ui/checkbox.tsx:19,20,24`
- `mobile/components/SelectItemSheet.tsx:83`

**Implementation steps:**
1. In `checkbox.tsx:19`, change `w-5 h-5` → `w-11 h-11` (44pt). Add `flex-shrink-0`.
2. In `checkbox.tsx:20`, change unchecked border from `border-border` → `border-foreground-secondary` (`#D1D5DB`, ~11:1 contrast).
3. In `checkbox.tsx:24`, change checkmark size from `text-xs` → `text-lg`.
4. In `SelectItemSheet.tsx:83`, increase row padding from `py-3` → `py-4` to accommodate the larger checkbox.

---

### Task 19 — Explain JOB-LEVEL ITEMS Section in Picker
**Issue:** #19 | **Priority:** Medium

The "JOB-LEVEL ITEMS" section header in the room item picker has no explanation. Users adding items to a room have no context for what "job-level" means or why these items appear.

**Root cause:** `mobile/components/SelectItemSheet.tsx:38–45` constructs sections with a bare `label: 'Job-Level Items'` header. The `Row` type has no `description` field. Items with `isJobLevel: true` are stored under the `'job'` key rather than a room ID (as used in `rooms/new.tsx:44–49`).

**Affected files:**
- `mobile/components/SelectItemSheet.tsx:16–18,38–45,70–72,74–79`

**Implementation steps:**
1. Add `description?: string` to the `Row` header type (line 16–18).
2. Update the Job-Level Items section constructor (line 43):
   ```ts
   { type: 'header' as const, label: 'Job-Level Items', description: 'These items apply to the entire job, not a specific room.' }
   ```
3. Update header rendering (lines 74–79) to render the description below the label:
   ```tsx
   <View>
     <Text className="text-xs font-semibold text-hint uppercase tracking-widest px-4 pt-3 pb-1.5 bg-muted">
       {row.label}
     </Text>
     {row.description && (
       <Text className="text-xs text-muted-foreground px-4 pb-2">{row.description}</Text>
     )}
   </View>
   ```

---

### Task 20 — Add Unit Legend to Item Picker *(Post-MVP)*
**Issue:** #20 | **Priority:** Post-MVP

Item names include "– SF", "– LF", and "#" suffixes with no explanation for non-industry users.

**Root cause:** Units are embedded in item name strings in `mobile/lib/catalogItems.ts` (e.g., line 9: `"Tear Out Carpet – SF"`). No unit field exists on `CatalogItem`. The picker renders raw item names with no legend.

**Affected files:**
- `mobile/lib/catalogItems.ts` — add utility functions
- `mobile/components/SelectItemSheet.tsx` — add legend and unit badges
- `mobile/components/ui/unit-legend.tsx` — new component

**Implementation steps:**
1. Add utility functions to `catalogItems.ts`:
   ```ts
   export function extractUnit(name: string): string | null {
     if (name.endsWith(' - SF')) return 'SF';
     if (name.endsWith(' - LF')) return 'LF';
     if (name.endsWith(' #')) return '#';
     return null;
   }
   ```
2. Create `mobile/components/ui/unit-legend.tsx` — a `<View>` with `<Text className="text-xs text-muted-foreground px-4 py-2">SF = Square Feet  ·  LF = Linear Feet  ·  # = Count</Text>`.
3. In `SelectItemSheet.tsx`, insert `<UnitLegend />` after the search input (before the FlatList, around line 64).
4. In item row rendering (line 87), display unit as a small muted badge next to the item name.

---

## Room View Screen

### Task 21 — Add "+ Add Items" Button to Room View Screen
**Issue:** #21 | **Priority:** Critical

The room view screen shows "No items" but has no CTA. Users cannot add items to an existing room from this screen — they must back out and use the Add Room flow.

**Root cause:** `mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx:62–66` renders an `<EmptyState>` with no action button. No item creation mutation or catalog modal state exists in this screen. The entire add-items flow only exists in `rooms/new.tsx`.

**Affected files:**
- `mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx:1–72`
- `mobile/lib/hooks/useAddItemsToRoom.ts` — new hook
- `mobile/components/SelectItemSheet.tsx` — reuse as-is

**Implementation steps:**
1. Create `mobile/lib/hooks/useAddItemsToRoom.ts`:
   ```ts
   export function useAddItemsToRoom(jobId: string, roomId: string) {
     const api = useApiClient();
     const queryClient = useQueryClient();
     return useMutation({
       mutationFn: async (itemNames: string[]) => {
         await Promise.all(itemNames.map((itemName) => {
           const cat = CATALOG_ITEMS.find((i) => i.name === itemName);
           const key = cat?.isJobLevel ? 'job' : roomId;
           return api.post(`/jobs/${jobId}/line-items`, { item_name: itemName, quantities: { [key]: '' } });
         }));
       },
       onSuccess: () => queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'line-items'] }),
     });
   }
   ```
2. In `[roomId].tsx`, add state: `const [selectedItems, setSelectedItems] = useState<string[]>([])` and `const [sheetVisible, setSheetVisible] = useState(false)`.
3. Add the `useAddItemsToRoom(jobId, roomId)` hook.
4. Replace `ListEmptyComponent` with a custom empty state that includes a `<Button onPress={() => setSheetVisible(true)}>+ Add Items</Button>`.
5. Also add a button in `ListHeaderComponent` (after the room name) so users can add more items even when the room is non-empty.
6. Add `<SelectItemSheet>` at the bottom of the component, wired to `selectedItems`, `setSelectedItems`, and an `onClose` that calls `addItemsMutation.mutateAsync(selectedItems)` then clears selection.

---

### Task 22 — Add Rename/Edit Affordance to Room View
**Issue:** #22 | **Priority:** Medium

The room view shows the room name but has no way to rename or edit it.

**Root cause:** `mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx:26` configures `Stack.Screen` with only a `title`. Rooms are stored as a JSONB array on the job record. Renaming requires a `PATCH /jobs/:id` with the full updated `rooms` array.

**Affected files:**
- `mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx:26`
- `mobile/lib/hooks/useUpdateRoom.ts` — new hook
- `mobile/components/EditRoomSheet.tsx` — new component

**Implementation steps:**
1. Create `mobile/lib/hooks/useUpdateRoom.ts` — `useMutation` that calls `api.patch('/jobs/${jobId}', { rooms: updatedRoomsArray })` where `updatedRoomsArray` replaces the target room's name while preserving others. On success, invalidate `['jobs', jobId]`.
2. Create `mobile/components/EditRoomSheet.tsx` — a modal with a name `<Input>`, Save, and Cancel. Uses React Hook Form with `required` validation. Accepts `visible`, `roomName`, `onSave(newName)`, `onClose` props.
3. In `[roomId].tsx`, add `const [editSheetVisible, setEditSheetVisible] = useState(false)` and `useUpdateRoom(jobId)`.
4. Update `Stack.Screen` (line 26) to add `headerRight` with an "Edit" `<Pressable>` that opens the sheet.
5. Render `<EditRoomSheet>` at the bottom of the component.

---

### Task 23 — Improve Quantity Display and Context in Room View
**Issue:** #23 | **Priority:** Medium

Room items are displayed with a bare `TextInput` for quantity editing, lacking unit context (SF, LF, #) and clear labeling.

**Root cause:** The room view (`[roomId].tsx:35–59`) already has an inline TextInput for quantity editing and the `useRoomView` hook already fetches and exposes items with editable quantities. The gap is that no unit suffix is shown alongside the input and the input has no visual label/affordance (no "Qty:" prefix, no keyboard type set).

**Affected files:**
- `mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx:35–59`
- `mobile/lib/hooks/useRoomView.ts:11–17,81–95`

**Implementation steps:**
1. In `useRoomView.ts`, add optional `unit?: string` to the `RoomViewItem` type (line 11–17). In the items map (line 81–95), extract the unit suffix from `item_name`:
   ```ts
   const unit = item_name.endsWith(' - SF') ? 'SF'
               : item_name.endsWith(' - LF') ? 'LF'
               : item_name.endsWith(' #') ? '#'
               : undefined;
   ```
2. In `[roomId].tsx:45–56`, update the row layout to show:
   - Item name (without suffix, on the left)
   - A `<TextInput>` with `keyboardType="decimal-pad"`, `placeholder="0"`
   - Unit label next to the input (e.g., `<Text className="text-sm text-muted-foreground">{item.unit}</Text>`)
   - Loading spinner (`isSavingById[item.lineItemId]`) to the right

---

## General / Cross-Cutting

### Task 24 — Fix Secondary Text Contrast (WCAG AA)
**Issue:** #24 | **Priority:** High

Secondary text (`text-hint`, `#6B7280`) has a 3.56:1 contrast ratio on the dark background (`#0F172A`), and only 2.40:1 on muted backgrounds (`#1F2937`). WCAG AA requires 4.5:1.

**Root cause:** `mobile/lib/colors.ts:28` defines `foregroundHint: '#6B7280'`. This token propagates via Tailwind to all `text-hint` usages — section headers, input labels, placeholders, badge text — across 8+ files. No code changes in those files are required if the token value is updated.

**Affected files:**
- `mobile/lib/colors.ts:28` — one-line fix; all other files update automatically

**Implementation steps:**
1. In `colors.ts:28`, change:
   ```ts
   foregroundHint: '#6B7280',
   ```
   to:
   ```ts
   foregroundHint: '#A0A9B8',
   ```
   This achieves ~4.52:1 on `#0F172A` (meets AA) and ~2.85:1 on `#1F2937` (improved from 2.40:1). For more headroom, use `#B5BCC8` (~4.9:1 on background).
2. Test visual appearance across all screens — no other code changes needed. If the `badge.tsx` secondary variant (line 10 uses `text-hint` for both text and tinted background) looks off, adjust that variant separately.

---

### Task 25 — Improve Section Header Legibility
**Issue:** #25 | **Priority:** Medium

Section headers (ROOMS, INSURED, DATES, etc.) use `text-xs` (12px) + `text-hint` — too small and too low contrast for primary navigation cues. Styling is duplicated inline across 11 instances in 5 files.

**Root cause:** No shared `SectionHeader` component exists. All instances copy the same Tailwind class string. The `text-xs` size and `text-hint` color (addressed in Task 24) are applied uniformly.

**Affected files:**
- `mobile/components/ui/section-header.tsx` — new component
- `mobile/components/ui/index.ts` — add export
- `mobile/app/(app)/jobs/[id]/index.tsx:56–58`
- `mobile/app/(app)/jobs/[id]/edit.tsx:104–106,162–164,195–197,238–240`
- `mobile/app/(app)/jobs/new.tsx:81–83,140–142,173–175,217–219`
- `mobile/app/(app)/jobs/[id]/rooms/new.tsx:85–87`
- `mobile/components/SelectItemSheet.tsx:76–78`

**Implementation steps:**
1. Create `mobile/components/ui/section-header.tsx`:
   ```tsx
   export function SectionHeader({ children, hasAccent = true, className, ...props }) {
     return (
       <View className={cn('flex-row items-center', className)} {...props}>
         {hasAccent && <View className="w-1 h-5 bg-primary rounded-full mr-2" />}
         <Text className="text-sm font-semibold text-foreground uppercase tracking-widest">
           {children}
         </Text>
       </View>
     );
   }
   ```
   Changes vs current: `text-xs` → `text-sm`; `text-hint` → `text-foreground`; adds optional orange left accent bar.
2. Export from `mobile/components/ui/index.ts`.
3. Replace all 11 inline header `<Text>` instances with `<SectionHeader>`, preserving surrounding margin/padding classes. In `SelectItemSheet.tsx`, pass `hasAccent={false}` since the section header sits on a muted background.

---

### Task 26 — Add Loading Skeletons and Error+Retry States to All Data Screens
**Issue:** #26 | **Priority:** High

No loading skeletons or error recovery exist. Slow API responses show blank screens. Failed requests leave users stuck with no way to retry.

**Root cause:** All three data-dependent screens show a plain `<ActivityIndicator>` during load (no skeleton) and display an error message without a retry button. The room view screen has no error handling at all. No `Skeleton` component exists in the UI library.

**Affected files:**
- `mobile/components/ui/skeleton.tsx` — new component
- `mobile/components/ui/index.ts` — add export
- `mobile/lib/hooks/useJobsList.ts` — expose `isError`, `refetch`
- `mobile/lib/hooks/useJobDetail.ts` — expose `isError`, `refetch`
- `mobile/lib/hooks/useJobLineItemSummary.ts` — expose `isError`, `refetch`
- `mobile/lib/hooks/useRoomView.ts` — expose error states, `refetch` methods
- `mobile/app/(app)/index.tsx:8–23`
- `mobile/app/(app)/jobs/[id]/index.tsx:10–26`
- `mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx:13–20` + missing error handling

**Implementation steps:**
1. Create `mobile/components/ui/skeleton.tsx` with a `<SkeletonListItem />` component: an animated (via Reanimated's `useSharedValue` + interpolateColor) placeholder that matches `ListItem` dimensions.
2. In each hook file, add `isError` and `refetch` (TanStack Query already provides these from `useQuery`/`useInfiniteQuery`) to the return object.
3. In `useRoomView.ts`, expose `lineItemsIsError`, `jobDetailIsError`, and both `refetch` methods. Expose `saveMutation.isError` and `saveMutation.error` as `saveError` / `isSaveError`.
4. For each screen:
   - **Loading state:** Replace `<ActivityIndicator>` with a `<FlatList data={Array(5).fill(null)} renderItem={() => <SkeletonListItem />} />`.
   - **Error state:** Replace bare error text with an `<EmptyState title="Failed to load" subtitle={error.message} action={{ label: 'Retry', onPress: refetch }} />`.
5. In the room view screen, add explicit error handling (currently absent entirely). Show error + retry identical to the pattern above.
6. In `index.tsx` (jobs list), update the `ListFooterComponent` to show `<SkeletonListItem />` during `isFetchingNextPage`.
