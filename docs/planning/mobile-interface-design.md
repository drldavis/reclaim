# Reclaim — Mobile Interface Design

> Finalized screen interfaces, component contracts, and navigation design for the React Native / Expo mobile app.

---

## Route Structure

```
app/
├── (auth)/
│   └── sign-in.tsx
└── (app)/
    ├── _layout.tsx
    ├── index.tsx                    # Jobs list
    └── jobs/
        ├── new.tsx                  # Create job (details form only)
        └── [id]/
            ├── index.tsx            # Job detail + room list
            ├── edit.tsx             # Edit job fields
            └── rooms/
                ├── new.tsx          # Add room + pick items
                └── [roomId].tsx     # Room view (quantities)
```

---

## Navigation Flow

```
Jobs list
  └─push──▶ /jobs/new
               └─replace (on save)──▶ /jobs/[id]
                                          └─push──▶ /jobs/[id]/rooms/new
                                                        └─back (on confirm)──▶ /jobs/[id]
                                          └─push──▶ /jobs/[id]/rooms/[roomId]
                                                        └─back──▶ /jobs/[id]
```

**Key rule:** Job is saved to the DB after the details form (`/jobs/new`). All subsequent screens operate against the real job ID. No draft state.

---

## Screen Interfaces

### `index.tsx` — Jobs List

```ts
type JobsListScreenProps = void

type JobsListParams = {}  // root screen, no params

function useJobsList(): {
  jobs: {
    id: string
    insuredName: string | null
    propertyAddress: string | null
    dateOfLoss: string | null
    status: 'active' | 'completed' | 'archived'
  }[]
  isLoading: boolean
  error: Error | null
  fetchNextPage: () => void
  hasNextPage: boolean
}

// Navigation emitted:
// router.push('/jobs/new')                — FAB / "Create Job"
// router.push(`/jobs/${id}`)              — row tap
```

---

### `jobs/new.tsx` — Create Job

```ts
type NewJobScreenProps = void

type NewJobParams = {}  // no params — not a deep-link entry point

type NewJobFormValues = {
  insuredName: string
  insuredPhone: string
  insuredEmail: string
  propertyAddress: string
  dateOfLoss: string          // ISO date string "YYYY-MM-DD"
  dateStarted: string
  insuranceCompany: string
  policyNumber: string
  claimNumber: string
  adjusterName: string
  adjusterPhone: string
}

// State: React Hook Form only. No Zustand. No TanStack Query (pre-creation).
// On submit: POST /jobs → router.replace(`/jobs/${newJob.id}`)
// On cancel: router.back() → jobs list
```

---

### `jobs/[id]/index.tsx` — Job Detail

```ts
type JobDetailScreenProps = void

type JobDetailParams = {
  id: string  // job UUID
}

function useJobDetail(id: string): {
  job: {
    id: string
    insuredName: string | null
    propertyAddress: string | null
    dateOfLoss: string | null
    status: 'active' | 'completed' | 'archived'
    rooms: { id: string; name: string }[]
  } | null
  isLoading: boolean
  error: Error | null
}

function useJobLineItemSummary(id: string): {
  // Item counts per room — derived from line_items.quantities
  itemCountByRoom: Record<string, number>  // roomId → count
  isLoading: boolean
}

// Navigation emitted:
// router.push(`/jobs/${id}/rooms/new`)              — "Add Room"
// router.push(`/jobs/${id}/rooms/${roomId}`)        — room row tap
// router.push(`/jobs/${id}/edit`)                   — edit job fields
```

---

### `jobs/[id]/rooms/new.tsx` — Add Room

```ts
type NewRoomScreenProps = void

type NewRoomParams = {
  id: string  // jobId
}

type NewRoomFormValues = {
  roomName: string
}

// Selected items tracked in local component state (not Zustand — scoped to this screen).
// Item picker rendered as a bottom sheet; sheet visibility in local state.

// On confirm:
//   PATCH /jobs/{id}          — append room to rooms JSONB array
//   POST /jobs/{id}/line-items — one per selected item, with quantities[roomId] = ""
//   router.back()             — return to job detail

// On back without confirming: router.back(), no writes made
```

---

### `jobs/[id]/rooms/[roomId].tsx` — Room View

```ts
type RoomViewScreenProps = void

type RoomViewParams = {
  id: string      // jobId
  roomId: string  // room UUID (references job.rooms[n].id)
}

function useRoomView(jobId: string, roomId: string): {
  roomName: string | null
  items: {
    lineItemId: string
    itemName: string
    quantity: string   // raw string from quantities[roomId], empty if unset
    isDirty: boolean
  }[]
  isLoading: boolean
  updateQuantity: (lineItemId: string, value: string) => void
  saveQuantity: (lineItemId: string) => void   // called on blur
  isSavingById: Record<string, boolean>
}

// Quantity strings are free-form ("24 SF", "12 LF", "AH").
// Autosave on blur via PATCH /line-items/{id}.
// No explicit "save all" — each field saves independently.
```

---

## SelectItem Component

Used as a bottom sheet inside `rooms/new.tsx`.

```ts
type CatalogItem = {
  name: string        // exact string stored as item_name (e.g. "Tear Out Carpet - SF")
  isJobLevel: boolean // true for items 78–83 (PPE, haul debris, etc.)
}

type SelectItemSheetProps = {
  visible: boolean
  selectedItems: string[]               // item names currently selected
  onToggle: (itemName: string) => void
  onClose: () => void
}

// Internally renders all 83 items, grouped:
//   Group 1: Room-level items (1–77)
//   Group 2: Job-level items (78–83)
// Search/filter is local state inside this component.
// catalogItems imported from a hardcoded constant — never fetched.
```

**Job-level items** (PPE, haul debris — items 78–83): when selected in the New Room View, they are saved with the `"job"` sentinel key in `quantities` rather than the room UUID. The component surfaces this transparently; the caller does not need to handle it specially — the save logic in `rooms/new.tsx` checks `item.isJobLevel` before constructing the quantities map.

---

## State Management Summary

| Concern | Tool | Notes |
|---|---|---|
| Server data (jobs, line items) | TanStack Query | All fetching and caching |
| Job details form | React Hook Form | `new.tsx` and `edit.tsx` |
| Room name form | React Hook Form | `rooms/new.tsx` |
| Selected items (new room) | Local component state | Scoped to `rooms/new.tsx`, discarded on back |
| Inline quantity edits | Hook-local state + TanStack mutation | Per-item dirty tracking in `useRoomView` |
| Sheet/modal visibility | Local component state | No Zustand needed |

---

## Key Design Decisions

- **No Zustand draft for creation flow.** The job is persisted after step 1. The DB is the draft. A job with no rooms is acceptable for MVP.
- **Rooms/new is a pushed route, not a step in a wizard.** Back gesture discards the in-progress room. Confirm saves it. This matches the OS back-navigation mental model.
- **SelectItem is a bottom sheet, not a route.** Avoids Expo Router back-navigation param-passing complexity.
- **Item quantities are free-form strings.** No client-side parsing or validation. Server stores and returns them as-is.
- **Job-level items write to `"job"` sentinel key.** `rooms/new.tsx` handles this; `SelectItem` just exposes `isJobLevel` on each item.
