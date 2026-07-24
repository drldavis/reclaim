# REC-21 — Room view looks off

- **Ticket:** [REC-21](https://linear.app/reclaimconstruction/issue/REC-21/room-view-looks-off)
- **Branch:** `REC-21`
- **Created:** 2026-07-23 14:19

## Problem

After the photos grid landed, the room view screen
(`mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx`) reads as broken. Four causes,
all in that one file plus the shared FAB:

**1. Two different "add" grammars on one screen.** Photos has an inline `+` tile
inside its grid (`mobile/components/PhotoGrid.tsx:96-104`). Line items has a
floating amber FAB (`[roomId].tsx:257`). A FAB reads as "the action for this
screen," but the screen now has two peer sections and the FAB serves only one.

**2. Room view is inconsistent with its structural sibling.** Job detail
(`mobile/app/(app)/jobs/[id]/index.tsx`) is the same shape — a sectioned screen
where each section owns its add action — and it uses inline outline buttons:
`+ Add Room` (`index.tsx:291-300`) and `+ Add Job Items` (`index.tsx:335-344`).
The FAB pattern otherwise appears only on the jobs list
(`mobile/app/(app)/index.tsx:167`), a single-purpose screen where it fits. Room
view borrowed the wrong parent's pattern.

**3. The FAB collides with the grid.** `[roomId].tsx:201` sets
`paddingBottom: 100` — a magic number tuned to clear the FAB. With enough photos
the FAB floats on top of the bottom-right tile, and that tile is tappable.

**4. The empty state hijacks the layout.** `[roomId].tsx:203-209` wraps
`EmptyState` in `flex-1 items-center justify-center` inside a `flexGrow: 1`
contentContainer, so with zero items it absorbs all remaining height and pushes
the `PHOTOS` header into the middle of the screen. The `LINE ITEMS` header is
also only rendered in the non-empty branch, so the screen loses its structure
exactly when the user most needs to see what goes where.

Secondary: `mobile/lib/theme.md` usage rule 2 — "amber fills one thing per
screen." The header title and the FAB are currently both amber-filled.

## Decision

Adopt the job-detail pattern: drop the FAB from room view and give the Line
Items section its own inline `+ Add Items` outline button, mirroring
`+ Add Job Items`. This fixes all four causes at once — same grammar in both
sections, no overlay, no magic padding, and the section header always renders.

**Two options were rejected:**

- *Keep the FAB and only fix the layout.* Cheapest, but leaves the two-grammars
  mismatch and the FAB still overlays photos on a long grid.
- *Sticky bottom action bar with `Add Items` + `Add Photos`.* Heavier chrome, a
  new component, and it duplicates the `+` tile that already exists in the grid.
  Over-built for two sections.

**One deliberate deviation from the original sketch:** the `EmptyState` for line
items is removed outright rather than resized to fit inside its section. Job
detail renders nothing when a section is empty and lets the outline button carry
the message. Keeping a centered "No items / No items added to this room." block
directly above a left-aligned `+ Add Items` button would be both redundant and
visually awkward. Section header + button is the whole empty state.

## Changes

All changes are in `mobile/app/(app)/jobs/[id]/rooms/[roomId].tsx`. **Do not
modify `mobile/components/ui/fab.tsx`** — the `FAB` component stays; the jobs
list still uses it.

### 1. Restructure the ScrollView body

Replace the current line-items block (the `items.length === 0 ? … : …`
conditional at lines 203-241) and the photos block (lines 244-254) with two
sections built the same way, so both read identically:

```tsx
<ScrollView contentContainerStyle={{ paddingBottom: 40 }}>
  {/* LINE ITEMS */}
  <View className="px-4 pt-4">
    <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-2">
      Line Items
    </Text>
    {items.length > 0 && (
      <ListCard>
        {/* unchanged: the existing items.map(...) body, verbatim */}
      </ListCard>
    )}
    <View className="py-3">
      <Button
        variant="outline"
        size="sm"
        className="self-start"
        onPress={() => setSheetVisible(true)}
      >
        + Add Items
      </Button>
    </View>
  </View>

  {/* PHOTOS */}
  <View className="px-4 pt-4">
    <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-2">
      Photos
    </Text>
    <PhotoGrid
      photos={roomPhotos}
      onAdd={handleAddPhoto}
      onOpenPhoto={handleOpenPhoto}
      onRetryUpload={retryPhotoUpload}
    />
  </View>
</ScrollView>
```

Specifically:

- `contentContainerStyle` becomes `{ paddingBottom: 40 }` — drop both
  `flexGrow: 1` and `paddingBottom: 100`. (`40` matches job detail's
  `index.tsx:248`.)
- The line-items section header now renders unconditionally, outside the
  `items.length` check.
- The `items.map(...)` rendering inside `<ListCard>` is unchanged — same
  `findCatalogItem` / `unitForValue` / `Separator` / `ListItem` logic. Do not
  refactor it.
- The photos section's top padding changes from `pt-6` to `pt-4` so both
  sections use the same rhythm as job detail's sections.

### 2. Remove the FAB from this screen

- Delete `<FAB label="Add Items" onPress={() => setSheetVisible(true)} />`
  (line 257).
- Delete the `FAB` import (line 24). Note it is imported from
  `../../../../../components/ui/fab` directly rather than the barrel — the whole
  import line goes away.
- `sheetVisible` / `setSheetVisible` state and the `SelectItemSheet` stay exactly
  as they are; only the trigger moves.

### 3. Fix imports

- Remove `EmptyState` from the `components/ui` barrel import (line 26-32) — it
  becomes unused.
- Add `Button` to that same barrel import. Import from
  `../../../../../components/ui`, not from the individual file (see
  `mobile/CLAUDE.md`, "Design system").
- Leave `ListCard`, `ListItem`, `Separator`, `Text`, `BackButton` in place.

## Out of scope

- No change to `PhotoGrid`, the `+` tile, `PhotoViewer`, `CameraCaptureModal`,
  `LineItemSheet`, or `SelectItemSheet`.
- No change to `mobile/components/ui/fab.tsx` or to the jobs list screen.
- No change to any hook, the API, or the backend.
- No change to section order — Line Items stays above Photos.

## Verification

1. `cd mobile && npx tsc --noEmit` — must pass clean.
2. `cd mobile && npx expo lint` — must not introduce new warnings or errors
   (compare against the pre-change baseline; the repo is not warning-free).
3. Confirm by reading the diff that the following all hold:
   - `FAB` is no longer imported or rendered in `[roomId].tsx`.
   - `mobile/components/ui/fab.tsx` is untouched.
   - The `LINE ITEMS` header renders on both the empty and non-empty paths.
   - No `flexGrow: 1` and no `paddingBottom: 100` remain in the file.
4. Do **not** attempt to run the iOS simulator or the screenshot scripts —
   visual verification is handled by the reviewer after handoff.

Before reporting DONE, read `.agents/skills/readability-review/SKILL.md` and run
that review once over your own diff, per the repo `CLAUDE.md`.
