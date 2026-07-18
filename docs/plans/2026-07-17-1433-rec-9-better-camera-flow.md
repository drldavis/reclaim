# REC-9 — Better Camera Flow

**Ticket:** [REC-9](https://linear.app/reclaimconstruction/issue/REC-9/better-camera-flow) (Urgent)
**Branch/worktree:** `dallinrldavis/rec-9-better-camera-flow`

## Context

Taking photos in the app currently goes through `expo-image-picker`'s `launchCameraAsync`, whose iOS system UI forces a retake/use-photo confirmation after every single shot. Contractors documenting a room need to fire off many photos quickly. The confirm step is baked into the system picker and cannot be disabled, so the fix is a custom in-app camera screen built on `expo-camera` (the library `docs/prd/tech_spec.md` already sanctions; `react-native-vision-camera` was explicitly rejected there).

**Agreed UX (per discussion):**
- Shots accumulate locally on the camera screen; nothing uploads until **Done** (batch upload). User can review/discard bad shots before uploading.
- Controls: shutter, flash/torch toggle, Done, close. Feedback while shooting: shot counter + thumbnail of last capture.

The existing upload pipeline (`useRoomImages.uploadImage`) is concurrent and optimistic (pending tiles + per-shot retry) and needs no changes — Done just loops over the shots.

**REC-5 interaction** (uncommitted in `../reclaim.rec-5`, merging soon): REC-5 rewrites the upload *internals* — multipart `postForm` is replaced by presign → direct PUT to R2 via `expo/fetch` → confirm, with `expo-file-system`'s `File` supplying `content_length`. Critically, the hook's public contract is unchanged: `uploadImage({ uri, mimeType })`, same `pending`/`retry` semantics. The camera screen integrates identically under either version. To stay conflict-free with REC-5, this ticket must not touch `mobile/lib/hooks/useRoomImages.ts` or `mobile/lib/api.ts` (it doesn't). REC-5 also doesn't touch `[roomId].tsx`, `PhotoGrid`, or `PhotoViewer`, so the route move and prop relaxation won't conflict. `takePictureAsync` output is a `file://` cache URI, which `new File(uri)` handles fine post-merge. One post-merge behavior note: each upload becomes 3 requests (presign/PUT/confirm), so a burst of N shots fans out 3N requests — the hook already serializes retries per tile and runs tiles concurrently, so no camera-side throttling is planned unless device testing shows a problem.

## Changes

### 1. Dependency + config

- `npx expo install expo-camera` (SDK 54-compatible version).
- `mobile/app.json`: add the `expo-camera` plugin with `cameraPermission: "Reclaim uses your camera so you can take photos of rooms on a job."` (same string as today). Remove `cameraPermission` from the `expo-image-picker` plugin block (it no longer launches the camera); keep its `photosPermission` for the library path.
- Rebuild the dev client (`npm run ai-build` from `mobile/`) — expo-camera is a native module.

### 2. Camera as a room-screen-owned Modal (revised from a separate route)

> **Revision:** the first implementation used a separate `fullScreenModal` route. Review caught that `useRoomImages`'s `pending` state is per hook instance — the camera route uploaded from its own instance and unmounted on back, so failed uploads lost their failed-tile/retry UI and were silently dropped. Final design: the room screen renders the camera in a React Native `Modal` (`components/CameraCaptureModal.tsx`), keeps upload ownership in its own `useRoomImages` instance, and no routes change at all.

`CameraCaptureModal` props: `visible`, `onClose`, `onDone(shots: {uri}[])` — the component never imports `useRoomImages`; the room screen's `onDone` loops `uploadImage`. Local `shots` state resets whenever the modal closes.

### 3. Camera UI (inside `CameraCaptureModal.tsx`)

Key shape:

- `useCameraPermissions()` from expo-camera. If not granted, request on mount; on denial show the existing Alert copy ("Camera Access Needed / Enable camera access for Reclaim in Settings…") and `router.back()`.
- `<CameraView>` full-screen, `facing="back"`, `enableTorch` state toggled by the flash button, `animateShutter={false}` (faster perceived shutter).
- Shutter: `ref.takePictureAsync({ quality: 0.7 })` → returns a JPEG file URI (no ImageManipulator needed on this path — expo-camera output is already JPEG, matching the 0.7 compression convention). Push `{ uri }` into local `shots` state. Guard with an `isCapturing` flag/ref so rapid taps can't overlap captures (expo-camera can't overlap anyway); keep the disable window as short as the capture itself.
- Feedback: bottom bar with last-shot thumbnail (+ count badge) — tapping it opens the review viewer.
- Review/discard: reuse `components/PhotoViewer.tsx` over the local shots. Its `images` prop is typed `ImageRecord[]`; relax it to a minimal `{ id; url }[]` shape (it only reads those two fields) so local shots (`id: uri, url: uri`) fit without fake records. Its built-in delete-confirm maps to removing a shot from local state.
- **Done**: `onDone(shots)` then `onClose()` — the room screen loops `uploadImage({ uri, mimeType: "image/jpeg" })` from its own hook instance, so uploads show as pending/failed/retry tiles in the grid (existing behavior).
- **Close (X)**: if shots exist, `Alert.alert` confirm ("Discard N photos?") before closing; otherwise just close.
- All icon-only controls get `accessibilityLabel`s (VoiceOver + Maestro requirement from mobile/CLAUDE.md).
- Controls are small inline Pressables within the screen (no new design-system components).

### 4. Wire entry points (`[roomId].tsx`)

- headerRight camera icon: `setCameraVisible(true)` instead of `takePhoto()`.
- `handleAddPhoto` action sheet "Take Photo": same.
- Delete `takePhoto()`; `chooseFromLibrary()`, `toJpegAsset`, and `PICKER_OPTIONS` stay for the library path (drop the now-unused camera bits of PICKER_OPTIONS if nothing else references them).

## Files touched

| File | Change |
| --- | --- |
| `mobile/package.json` / lockfile | add `expo-camera` |
| `mobile/app.json` | expo-camera plugin; trim image-picker plugin |
| `mobile/components/CameraCaptureModal.tsx` | new feature component (full-screen Modal camera) |
| `mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx` | entry points open the modal; remove `takePhoto`; `onDone` uploads |
| `mobile/components/PhotoViewer.tsx` | relax `images` prop to `{ id; url }[]` |

## Verification

Simulator has **no camera** (documented caveat in `docs/tasks/room-images-plan.md`) — `CameraView` renders black there. Split verification:

**Simulator (Claude, via Maestro + screenshots):**
1. Rebuild dev client, sign in, navigate to a room.
2. Both entry points open the camera screen full-screen; layout/controls render; screenshot per project convention.
3. Permission-denied path shows the Alert and returns.
4. Regression: "Choose from Library" multi-select still uploads (pending tiles → grid).
5. `npx expo lint`.

**Physical device (Dallin):**
- Rapid multi-shot: several captures in quick succession without confirms; counter/thumbnail update; discard one in review; Done → all remaining appear in the room grid; torch toggle works.

## Risks

- expo-camera on new-arch SDK 54 is well-trodden; main unknown is shutter latency between shots on older devices — the `isCapturing` guard keeps taps from silently dropping, but true burst speed is device-bound.
- `PhotoViewer` (react-native-image-viewing, itself a Modal) is presented from inside the camera Modal — nested-modal presentation is NOT verifiable on the simulator (no camera → no shots → no thumbnail to tap). Must be checked on device during the review/discard test.
