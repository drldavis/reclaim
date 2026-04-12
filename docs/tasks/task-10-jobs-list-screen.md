# Plan: Task 10 — Jobs List Screen

## Context
Task 9 scaffolded all mobile route files as placeholder stubs. This task replaces `app/(app)/index.tsx` with a real, functional Jobs List screen. The screen fetches paginated jobs from `GET /jobs`, displays them in a scrollable list, and navigates to the job detail or create-job screens. This is the app's home screen — every user lands here after sign-in.

---

## Step 1 — TanStack Query Hook (`lib/hooks/useJobsList.ts`)

Create `mobile/lib/hooks/useJobsList.ts`. This hook encapsulates all server-state logic for the jobs list. The `useApiClient` hook returns a client bound to the current session — pass it into the query function via closure, not by calling it inside `queryFn`.

```ts
import { useInfiniteQuery } from '@tanstack/react-query';
import { useApiClient } from '../api';

const PAGE_SIZE = 20;

type Job = {
  id: string;
  insured_name: string | null;
  property_address: string | null;
  date_of_loss: string | null;
  status: 'active' | 'completed' | 'archived';
};

type JobsPage = {
  jobs: Job[];
  total: number;
};

export function useJobsList() {
  const api = useApiClient();

  const query = useInfiniteQuery<JobsPage>({
    queryKey: ['jobs'],
    queryFn: ({ pageParam = 0 }) =>
      api.get<JobsPage>(`/jobs?limit=${PAGE_SIZE}&offset=${pageParam}`),
    getNextPageParam: (lastPage, allPages) => {
      const fetched = allPages.flatMap((p) => p.jobs).length;
      return fetched < lastPage.total ? fetched : undefined;
    },
    initialPageParam: 0,
  });

  const jobs = query.data?.pages.flatMap((p) => p.jobs) ?? [];

  return {
    jobs,
    isLoading: query.isLoading,
    error: query.error as Error | null,
    fetchNextPage: query.fetchNextPage,
    hasNextPage: query.hasNextPage ?? false,
    isFetchingNextPage: query.isFetchingNextPage,
  };
}
```

> **Note on API response shape:** The Go API currently returns a JSON array for `GET /jobs`, not an object with `jobs` and `total` fields. Two options:
> 1. Update the Go handler to return `{"jobs": [...], "total": N}` — required for proper infinite scroll with a known total.
> 2. Use a simpler cursor approach: if the returned array length equals `PAGE_SIZE`, assume there's a next page.
>
> **Go with option 2 for MVP** — avoids a backend change. Replace `JobsPage` with `Job[]` and simplify:

```ts
export function useJobsList() {
  const api = useApiClient();

  const query = useInfiniteQuery<Job[]>({
    queryKey: ['jobs'],
    queryFn: ({ pageParam = 0 }) =>
      api.get<Job[]>(`/jobs?limit=${PAGE_SIZE}&offset=${pageParam}`),
    getNextPageParam: (lastPage, allPages) => {
      if (lastPage.length < PAGE_SIZE) return undefined;
      return allPages.flatMap((p) => p).length;
    },
    initialPageParam: 0,
  });

  const jobs = query.data?.pages.flatMap((p) => p) ?? [];

  return {
    jobs,
    isLoading: query.isLoading,
    error: query.error as Error | null,
    fetchNextPage: query.fetchNextPage,
    hasNextPage: query.hasNextPage ?? false,
    isFetchingNextPage: query.isFetchingNextPage,
  };
}
```

---

## Step 2 — Jobs List Screen (`app/(app)/index.tsx`)

Replace the placeholder with the real implementation.

```tsx
import { useRouter } from 'expo-router';
import {
  ActivityIndicator,
  FlatList,
  StyleSheet,
  Text,
  TouchableOpacity,
  View,
} from 'react-native';
import { useJobsList } from '../../lib/hooks/useJobsList';

export default function JobsListScreen() {
  const router = useRouter();
  const { jobs, isLoading, error, fetchNextPage, hasNextPage, isFetchingNextPage } =
    useJobsList();

  if (isLoading) {
    return (
      <View style={styles.center}>
        <ActivityIndicator size="large" />
      </View>
    );
  }

  if (error) {
    return (
      <View style={styles.center}>
        <Text style={styles.errorText}>Failed to load jobs: {error.message}</Text>
      </View>
    );
  }

  return (
    <View style={styles.container}>
      <FlatList
        data={jobs}
        keyExtractor={(item) => item.id}
        renderItem={({ item }) => (
          <TouchableOpacity
            style={styles.row}
            onPress={() => router.push(`/jobs/${item.id}`)}
          >
            <Text style={styles.rowPrimary}>{item.insured_name ?? '(No name)'}</Text>
            {item.property_address ? (
              <Text style={styles.rowSecondary}>{item.property_address}</Text>
            ) : null}
            {item.date_of_loss ? (
              <Text style={styles.rowMeta}>Loss: {item.date_of_loss}</Text>
            ) : null}
          </TouchableOpacity>
        )}
        ItemSeparatorComponent={() => <View style={styles.separator} />}
        ListEmptyComponent={
          <View style={styles.center}>
            <Text style={styles.emptyText}>No jobs yet. Tap + to create one.</Text>
          </View>
        }
        onEndReached={() => {
          if (hasNextPage && !isFetchingNextPage) fetchNextPage();
        }}
        onEndReachedThreshold={0.3}
        ListFooterComponent={
          isFetchingNextPage ? <ActivityIndicator style={styles.footer} /> : null
        }
      />

      {/* FAB */}
      <TouchableOpacity
        style={styles.fab}
        onPress={() => router.push('/jobs/new')}
        accessibilityLabel="Create job"
      >
        <Text style={styles.fabText}>+</Text>
      </TouchableOpacity>
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: '#fff' },
  center: { flex: 1, alignItems: 'center', justifyContent: 'center', padding: 24 },
  errorText: { color: '#c00', textAlign: 'center' },
  emptyText: { color: '#888', textAlign: 'center' },
  row: { padding: 16 },
  rowPrimary: { fontSize: 16, fontWeight: '600' },
  rowSecondary: { fontSize: 14, color: '#444', marginTop: 2 },
  rowMeta: { fontSize: 12, color: '#888', marginTop: 2 },
  separator: { height: 1, backgroundColor: '#eee', marginLeft: 16 },
  footer: { paddingVertical: 16 },
  fab: {
    position: 'absolute',
    bottom: 32,
    right: 24,
    width: 56,
    height: 56,
    borderRadius: 28,
    backgroundColor: '#2563EB',
    alignItems: 'center',
    justifyContent: 'center',
    shadowColor: '#000',
    shadowOffset: { width: 0, height: 2 },
    shadowOpacity: 0.2,
    shadowRadius: 4,
    elevation: 4,
  },
  fabText: { color: '#fff', fontSize: 28, lineHeight: 32 },
});
```

---

## Step 3 — Create `lib/hooks/` Directory

Create the directory:
```
mobile/lib/hooks/
```

The `useJobsList.ts` hook lives here. Subsequent tasks add `useJobDetail.ts`, `useRoomView.ts`, etc. to the same directory.

---

## Verification

- [ ] Jobs list screen renders without TypeScript errors
- [ ] A list of jobs is displayed when the API returns data
- [ ] Empty state ("No jobs yet") is shown when `GET /jobs` returns `[]`
- [ ] Loading spinner shown while fetch is in progress
- [ ] Tapping a row navigates to `/jobs/:id`
- [ ] Tapping the FAB navigates to `/jobs/new`
- [ ] Scrolling to the bottom of a full page triggers a second fetch (if `jobs.length === PAGE_SIZE`)
- [ ] Error state shown if the API call fails
