# Plan: Task 16 — Room View Screen

## Context
Task 9 scaffolded `app/(app)/jobs/[id]/rooms/[roomId].tsx` as a placeholder. This task implements the Room View screen — the final screen in the app. The user sees a list of items for the room, each with an inline editable quantity field. Quantities are free-form strings (e.g. "24 SF", "12 LF", "AH"). Each field auto-saves on blur via `PATCH /line-items/:id`. No "save all" button — each field saves independently.

This screen also shows job-level items (PPE, haul debris) that were associated with the job when this room was created, since those items appear on the Demo Sheet alongside room items.

---

## Step 1 — `useRoomView` Hook (`lib/hooks/useRoomView.ts`)

```ts
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useRef, useState } from 'react';
import { useApiClient } from '../api';

type LineItem = {
  id: string;
  item_name: string;
  quantities: Record<string, string>;
};

type RoomViewItem = {
  lineItemId: string;
  itemName: string;
  quantity: string;
  isDirty: boolean;
  isJobLevel: boolean;
};

export function useRoomView(jobId: string, roomId: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  // Re-use the same query key as task 12's useJobLineItemSummary.
  const lineItemsQuery = useQuery<LineItem[]>({
    queryKey: ['jobs', jobId, 'line-items'],
    queryFn: () => api.get<LineItem[]>(`/jobs/${jobId}/line-items`),
    enabled: !!jobId,
  });

  const jobDetailQuery = useQuery<{ rooms: { id: string; name: string }[] }>({
    queryKey: ['jobs', jobId],
    queryFn: () => api.get(`/jobs/${jobId}`),
    enabled: !!jobId,
  });

  // Local dirty state for quantity fields — keyed by lineItemId.
  const [localQuantities, setLocalQuantities] = useState<Record<string, string>>({});
  const dirtyRef = useRef<Set<string>>(new Set());

  const saveMutation = useMutation({
    mutationFn: ({ lineItemId, quantity, quantityKey }: {
      lineItemId: string;
      quantity: string;
      quantityKey: string;
    }) =>
      api.patch(`/line-items/${lineItemId}`, { [quantityKey]: quantity }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'line-items'] });
    },
  });

  const [savingIds, setSavingIds] = useState<Record<string, boolean>>({});

  function updateQuantity(lineItemId: string, value: string) {
    setLocalQuantities((prev) => ({ ...prev, [lineItemId]: value }));
    dirtyRef.current.add(lineItemId);
  }

  async function saveQuantity(lineItemId: string) {
    if (!dirtyRef.current.has(lineItemId)) return;
    dirtyRef.current.delete(lineItemId);

    const quantity = localQuantities[lineItemId] ?? '';
    const lineItem = (lineItemsQuery.data ?? []).find((li) => li.id === lineItemId);
    const isJobLevel = lineItem
      ? 'job' in lineItem.quantities && !(roomId in lineItem.quantities)
      : false;
    const quantityKey = isJobLevel ? 'job' : roomId;

    setSavingIds((prev) => ({ ...prev, [lineItemId]: true }));
    try {
      await saveMutation.mutateAsync({ lineItemId, quantity, quantityKey });
    } finally {
      setSavingIds((prev) => ({ ...prev, [lineItemId]: false }));
    }
  }

  const roomName =
    jobDetailQuery.data?.rooms.find((r) => r.id === roomId)?.name ?? null;

  // Build the item list for this room. Include:
  // 1. Items that have an entry for this roomId in quantities.
  // 2. Job-level items (quantities["job"]) — always shown.
  const items: RoomViewItem[] = (lineItemsQuery.data ?? [])
    .filter((li) => roomId in li.quantities || 'job' in li.quantities)
    .map((li) => {
      const isJobLevel = 'job' in li.quantities && !(roomId in li.quantities);
      const quantityKey = isJobLevel ? 'job' : roomId;
      const serverQuantity = li.quantities[quantityKey] ?? '';
      const localQty = localQuantities[li.id];
      const quantity = localQty !== undefined ? localQty : serverQuantity;

      return {
        lineItemId: li.id,
        itemName: li.item_name,
        quantity,
        isDirty: dirtyRef.current.has(li.id),
        isJobLevel,
      };
    });

  return {
    roomName,
    items,
    isLoading: lineItemsQuery.isLoading || jobDetailQuery.isLoading,
    updateQuantity,
    saveQuantity,
    isSavingById: savingIds,
  };
}
```

> **Note on job-level item detection:** A line item is "job-level" if it has a `"job"` key in quantities but no entry for the current `roomId`. The `CATALOG_ITEMS` constant isn't imported here to avoid coupling; instead it's inferred from the quantities map structure.

---

## Step 2 — Room View Screen (`app/(app)/jobs/[id]/rooms/[roomId].tsx`)

```tsx
import { useLocalSearchParams } from 'expo-router';
import {
  ActivityIndicator,
  FlatList,
  StyleSheet,
  Text,
  TextInput,
  View,
} from 'react-native';
import { useRoomView } from '../../../../lib/hooks/useRoomView';

export default function RoomViewScreen() {
  const { id: jobId, roomId } = useLocalSearchParams<{ id: string; roomId: string }>();
  const { roomName, items, isLoading, updateQuantity, saveQuantity, isSavingById } =
    useRoomView(jobId, roomId);

  if (isLoading) {
    return (
      <View style={styles.center}>
        <ActivityIndicator size="large" />
      </View>
    );
  }

  return (
    <View style={styles.container}>
      <FlatList
        data={items}
        keyExtractor={(item) => item.lineItemId}
        ListHeaderComponent={
          <Text style={styles.roomTitle}>{roomName ?? 'Room'}</Text>
        }
        renderItem={({ item }) => {
          const { isJobLevel } = item;
          const isSaving = isSavingById[item.lineItemId] ?? false;

          return (
            <View style={styles.itemRow}>
              <View style={styles.itemNameContainer}>
                <Text style={styles.itemName}>{item.itemName}</Text>
                {isJobLevel && (
                  <Text style={styles.jobLevelBadge}>Job</Text>
                )}
              </View>
              <View style={styles.quantityContainer}>
                {isSaving && (
                  <ActivityIndicator size="small" style={styles.savingIndicator} />
                )}
                <TextInput
                  style={[styles.quantityInput, item.isDirty && styles.quantityDirty]}
                  value={item.quantity}
                  onChangeText={(val) => updateQuantity(item.lineItemId, val)}
                  onBlur={() => saveQuantity(item.lineItemId)}
                  placeholder="—"
                  placeholderTextColor="#ccc"
                  autoCapitalize="none"
                  autoCorrect={false}
                />
              </View>
            </View>
          );
        }}
        ItemSeparatorComponent={() => <View style={styles.separator} />}
        ListEmptyComponent={
          <View style={styles.center}>
            <Text style={styles.emptyText}>No items in this room.</Text>
          </View>
        }
        keyboardShouldPersistTaps="handled"
      />
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: '#fff' },
  center: { flex: 1, alignItems: 'center', justifyContent: 'center', padding: 24 },
  roomTitle: {
    fontSize: 20,
    fontWeight: '700',
    padding: 16,
    paddingBottom: 8,
  },
  itemRow: {
    flexDirection: 'row',
    alignItems: 'center',
    paddingVertical: 12,
    paddingHorizontal: 16,
  },
  itemNameContainer: { flex: 1, flexDirection: 'row', alignItems: 'center', flexWrap: 'wrap' },
  itemName: { fontSize: 14, color: '#111', flexShrink: 1 },
  jobLevelBadge: {
    fontSize: 10,
    color: '#2563EB',
    fontWeight: '600',
    backgroundColor: '#eff6ff',
    borderRadius: 4,
    paddingHorizontal: 5,
    paddingVertical: 1,
    marginLeft: 6,
  },
  quantityContainer: {
    flexDirection: 'row',
    alignItems: 'center',
    marginLeft: 8,
  },
  savingIndicator: { marginRight: 6 },
  quantityInput: {
    width: 80,
    borderWidth: 1,
    borderColor: '#ddd',
    borderRadius: 6,
    padding: 8,
    fontSize: 14,
    textAlign: 'center',
    color: '#111',
    backgroundColor: '#fafafa',
  },
  quantityDirty: { borderColor: '#f59e0b', backgroundColor: '#fffbeb' },
  separator: { height: 1, backgroundColor: '#f0f0f0' },
  emptyText: { color: '#888' },
});
```

---

## Notes

- **Quantity field width:** 80pt is wide enough for typical values like "24 SF", "12 LF", "AH". Longer values will scroll within the field.
- **Dirty indicator:** The quantity input has a yellow border while the value is unsaved (modified since last blur). This gives the user visual feedback that there are unsaved changes.
- **Save on blur:** Each field saves independently when focus leaves it (`onBlur`). No "save all" button. The saving spinner appears inside the row during the API call.
- **Shared query key:** `useRoomView` reuses the `['jobs', jobId, 'line-items']` query key introduced in task 13. The same cached data powers both the item-count summary on Job Detail and the inline editing here — no duplicate fetches.
- **Job-level items on room view:** Items like PPE and haul debris are shown on every room's view because they appear on every Demo Sheet. Their quantity is keyed to `"job"` not the room — one value across all rooms. The "Job" badge communicates this to the user. `isJobLevel` is derived inside the hook from the quantities structure (item has a `"job"` key but no entry for the current roomId) and exposed on each `RoomViewItem` — the screen does not need to consult `CATALOG_ITEMS` for this.

---

## Verification

- [ ] Screen renders without TypeScript errors
- [ ] Room name is shown as the list header
- [ ] All items associated with the room are listed
- [ ] Job-level items (PPE, haul debris) appear with a "Job" badge
- [ ] Quantity fields show the current saved value from the API
- [ ] Editing a field and tapping away (blur) triggers a PATCH and saves the value
- [ ] The yellow dirty border appears while a field has unsaved changes
- [ ] A saving spinner appears in the row during the PATCH call
- [ ] After saving, the field border returns to normal
- [ ] Values persist after navigating away and returning to the screen
- [ ] Multiple fields can be edited and each saves independently on blur
- [ ] Empty quantity field (`""`) is allowed and saves correctly
