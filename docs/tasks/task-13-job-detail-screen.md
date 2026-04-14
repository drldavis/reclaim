# Plan: Task 13 — Job Detail Screen

## Context
Task 9 scaffolded `app/(app)/jobs/[id]/index.tsx` as a placeholder. This task implements the real Job Detail screen. It is the hub for a job — it shows the job header (insured name, address, loss date) and a list of rooms with item counts. From here the user can add a room, tap into a room to view/edit items, or navigate to the edit-job screen.

This screen is also the landing page after job creation (task 11 redirects here via `router.replace`).

---

## Step 1 — TanStack Query Hooks

Create `mobile/lib/hooks/useJobDetail.ts`:

```ts
import { useQuery } from '@tanstack/react-query';
import { useApiClient } from '../api';

type Room = { id: string; name: string };

type Job = {
  id: string;
  insured_name: string | null;
  property_address: string | null;
  date_of_loss: string | null;
  status: 'active' | 'completed' | 'archived';
  rooms: Room[];
};

export function useJobDetail(id: string) {
  const api = useApiClient();

  const query = useQuery<Job>({
    queryKey: ['jobs', id],
    queryFn: () => api.get<Job>(`/jobs/${id}`),
    enabled: !!id,
  });

  return {
    job: query.data ?? null,
    isLoading: query.isLoading,
    error: query.error as Error | null,
  };
}
```

Create `mobile/lib/hooks/useJobLineItemSummary.ts`:

```ts
import { useQuery } from '@tanstack/react-query';
import { useApiClient } from '../api';

type LineItem = {
  id: string;
  job_id: string;
  item_name: string;
  quantities: Record<string, string>;
};

// Returns item count per room (how many items have a non-empty quantity for that room).
export function useJobLineItemSummary(jobId: string) {
  const api = useApiClient();

  const query = useQuery<LineItem[]>({
    queryKey: ['jobs', jobId, 'line-items'],
    queryFn: () => api.get<LineItem[]>(`/jobs/${jobId}/line-items`),
    enabled: !!jobId,
  });

  const itemCountByRoom: Record<string, number> = {};

  for (const item of query.data ?? []) {
    for (const [roomId, qty] of Object.entries(item.quantities)) {
      if (roomId === 'job') continue; // job-level items excluded from per-room counts
      if (qty !== '') {
        itemCountByRoom[roomId] = (itemCountByRoom[roomId] ?? 0) + 1;
      }
    }
  }

  // Also count total items selected per room (even with empty quantity).
  const itemSelectedByRoom: Record<string, number> = {};
  for (const item of query.data ?? []) {
    for (const roomId of Object.keys(item.quantities)) {
      if (roomId === 'job') continue;
      itemSelectedByRoom[roomId] = (itemSelectedByRoom[roomId] ?? 0) + 1;
    }
  }

  return {
    itemSelectedByRoom,
    isLoading: query.isLoading,
  };
}
```

> **Design note:** `itemSelectedByRoom` counts how many items are associated with a room (regardless of whether a quantity has been entered). This is what the UI displays on each room row — the user can see "3 items" even if quantities haven't been filled in yet.

---

## Step 2 — Job Detail Screen (`app/(app)/jobs/[id]/index.tsx`)

```tsx
import { useLocalSearchParams, useRouter } from 'expo-router';
import {
  ActivityIndicator,
  FlatList,
  StyleSheet,
  Text,
  TouchableOpacity,
  View,
} from 'react-native';
import { useJobDetail } from '../../../../lib/hooks/useJobDetail';
import { useJobLineItemSummary } from '../../../../lib/hooks/useJobLineItemSummary';

export default function JobDetailScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const router = useRouter();
  const { job, isLoading, error } = useJobDetail(id);
  const { itemSelectedByRoom } = useJobLineItemSummary(id);

  if (isLoading) {
    return (
      <View style={styles.center}>
        <ActivityIndicator size="large" />
      </View>
    );
  }

  if (error || !job) {
    return (
      <View style={styles.center}>
        <Text style={styles.errorText}>
          {error?.message ?? 'Job not found'}
        </Text>
      </View>
    );
  }

  return (
    <View style={styles.container}>
      {/* Job Header */}
      <View style={styles.header}>
        <Text style={styles.headerName}>{job.insured_name ?? '(No name)'}</Text>
        {job.property_address ? (
          <Text style={styles.headerSub}>{job.property_address}</Text>
        ) : null}
        {job.date_of_loss ? (
          <Text style={styles.headerMeta}>Loss date: {job.date_of_loss}</Text>
        ) : null}
        <TouchableOpacity
          style={styles.editLink}
          onPress={() => router.push(`/jobs/${id}/edit`)}
        >
          <Text style={styles.editLinkText}>Edit job details</Text>
        </TouchableOpacity>
      </View>

      {/* Rooms List */}
      <FlatList
        data={job.rooms}
        keyExtractor={(room) => room.id}
        renderItem={({ item: room }) => {
          const count = itemSelectedByRoom[room.id] ?? 0;
          return (
            <TouchableOpacity
              style={styles.roomRow}
              onPress={() => router.push(`/jobs/${id}/rooms/${room.id}`)}
            >
              <Text style={styles.roomName}>{room.name}</Text>
              <Text style={styles.roomMeta}>
                {count === 0 ? 'No items' : `${count} item${count !== 1 ? 's' : ''}`}
              </Text>
            </TouchableOpacity>
          );
        }}
        ItemSeparatorComponent={() => <View style={styles.separator} />}
        ListHeaderComponent={
          <Text style={styles.sectionHeader}>Rooms</Text>
        }
        ListEmptyComponent={
          <View style={styles.emptyRooms}>
            <Text style={styles.emptyText}>No rooms yet. Tap "Add Room" to get started.</Text>
          </View>
        }
      />

      {/* Add Room FAB */}
      <TouchableOpacity
        style={styles.fab}
        onPress={() => router.push(`/jobs/${id}/rooms/new`)}
        accessibilityLabel="Add room"
      >
        <Text style={styles.fabText}>+ Add Room</Text>
      </TouchableOpacity>
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: '#fff' },
  center: { flex: 1, alignItems: 'center', justifyContent: 'center', padding: 24 },
  errorText: { color: '#c00', textAlign: 'center' },

  header: {
    padding: 16,
    borderBottomWidth: 1,
    borderColor: '#eee',
    backgroundColor: '#f9fafb',
  },
  headerName: { fontSize: 20, fontWeight: '700' },
  headerSub: { fontSize: 14, color: '#444', marginTop: 4 },
  headerMeta: { fontSize: 12, color: '#888', marginTop: 2 },
  editLink: { marginTop: 10 },
  editLinkText: { fontSize: 14, color: '#2563EB' },

  sectionHeader: {
    fontSize: 13,
    fontWeight: '600',
    color: '#888',
    textTransform: 'uppercase',
    letterSpacing: 0.5,
    padding: 16,
    paddingBottom: 8,
  },
  roomRow: { padding: 16 },
  roomName: { fontSize: 16, fontWeight: '500' },
  roomMeta: { fontSize: 13, color: '#888', marginTop: 2 },
  separator: { height: 1, backgroundColor: '#eee', marginLeft: 16 },
  emptyRooms: { padding: 24, alignItems: 'center' },
  emptyText: { color: '#888', textAlign: 'center' },

  fab: {
    position: 'absolute',
    bottom: 32,
    right: 24,
    backgroundColor: '#2563EB',
    borderRadius: 24,
    paddingVertical: 12,
    paddingHorizontal: 20,
    shadowColor: '#000',
    shadowOffset: { width: 0, height: 2 },
    shadowOpacity: 0.2,
    shadowRadius: 4,
    elevation: 4,
  },
  fabText: { color: '#fff', fontSize: 16, fontWeight: '600' },
});
```

---

## Step 3 — Cache Invalidation

When the Add Room screen (task 14) saves a new room, it should invalidate `['jobs', id]` so the Job Detail screen re-fetches and shows the new room immediately. The Add Room screen will call:

```ts
queryClient.invalidateQueries({ queryKey: ['jobs', jobId] });
```

This is implemented in task 14 — noted here so the query key structure is understood.

---

## Verification

- [ ] Screen renders without TypeScript errors
- [ ] Job header shows insured name, property address, and date of loss
- [ ] Jobs with null fields show graceful fallback text
- [ ] Rooms list shows each room's name and item count
- [ ] Rooms with no items show "No items"
- [ ] Empty rooms list shows the empty-state message
- [ ] Tapping a room row navigates to `/jobs/:id/rooms/:roomId`
- [ ] Tapping "Edit job details" navigates to `/jobs/:id/edit`
- [ ] Tapping "Add Room" navigates to `/jobs/:id/rooms/new`
- [ ] After adding a room (task 14), returning to this screen shows the new room
- [ ] After creating a job (task 11), this screen loads correctly as the replace target
