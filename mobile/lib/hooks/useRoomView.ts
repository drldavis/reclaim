import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useApiClient } from '../api';

export type LineItemValue = {
  count: string;
  booleans: Record<string, boolean>;
  /** Selected choice per selection group, keyed by the group's choices joined with '/'. */
  selections: Record<string, string>;
};

export type LineItem = {
  id: string;
  item_name: string;
  item_data: Record<string, LineItemValue>;
};

type JobDetail = {
  insured_first_name: string | null;
  insured_last_name: string | null;
  rooms: { id: string; name: string }[];
};

export type RoomViewItem = {
  lineItemId: string;
  itemName: string;
  value: LineItemValue;
};

export const EMPTY_VALUE: LineItemValue = { count: '', booleans: {}, selections: {} };

// upsertLineItemValue adds a room's (or the "job" sentinel's) value for an item.
// line_items has a unique index on (job_id, item_name) — one row per item per
// job, with per-room values as keys inside item_data. So if a row for this item
// already exists (added via another room or at job level), we must PUT the
// room's value into it rather than POST a duplicate row.
export async function upsertLineItemValue(
  api: ReturnType<typeof useApiClient>,
  jobId: string,
  existingItems: LineItem[],
  itemName: string,
  key: string,
  value: LineItemValue,
): Promise<void> {
  const existing = existingItems.find((li) => li.item_name === itemName);
  if (!existing) {
    await api.post(`/jobs/${jobId}/line-items`, {
      item_name: itemName,
      item_data: { [key]: value },
    });
    return;
  }
  // Already has a value for this key — leave it alone rather than clobbering.
  if (key in existing.item_data) return;
  await api.put(`/line-items/${existing.id}/values/${encodeURIComponent(key)}`, value);
}

export function useRoomView(jobId: string, roomId: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  const lineItemsQuery = useQuery<LineItem[]>({
    queryKey: ['jobs', jobId, 'line-items'],
    queryFn: () => api.get<LineItem[]>(`/jobs/${jobId}/line-items`),
    enabled: !!jobId,
  });

  const jobDetailQuery = useQuery<JobDetail>({
    queryKey: ['jobs', jobId],
    queryFn: () => api.get(`/jobs/${jobId}`),
    enabled: !!jobId,
  });

  const saveMutation = useMutation({
    mutationFn: ({ lineItemId, value }: { lineItemId: string; value: LineItemValue }) =>
      api.put(`/line-items/${lineItemId}/values/${encodeURIComponent(roomId)}`, value),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'line-items'] });
    },
  });

  const addItemMutation = useMutation({
    mutationFn: (itemName: string) =>
      upsertLineItemValue(api, jobId, lineItemsQuery.data ?? [], itemName, roomId, EMPTY_VALUE),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'line-items'] });
    },
  });

  const removeItemMutation = useMutation({
    mutationFn: (lineItemId: string) => api.del(`/line-items/${lineItemId}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'line-items'] });
    },
  });

  const deleteRoomMutation = useMutation({
    mutationFn: () =>
      api.patch(`/jobs/${jobId}`, { remove_room: { id: roomId } }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['jobs', jobId] });
      queryClient.invalidateQueries({ queryKey: ['jobs', jobId, 'job-report-status'] });
    },
  });

  async function saveValue(lineItemId: string, value: LineItemValue) {
    await saveMutation.mutateAsync({ lineItemId, value });
  }

  async function confirmSelection(selectedNames: string[]) {
    const allItems = lineItemsQuery.data ?? [];
    const currentByName = new Map(
      allItems.filter((li) => roomId in li.item_data).map((li) => [li.item_name, li.id]),
    );
    const nextSelected = new Set(selectedNames);

    const toAdd = selectedNames.filter((name) => !currentByName.has(name));
    const toRemove = [...currentByName.entries()].filter(([name]) => !nextSelected.has(name));

    await Promise.all([
      ...toAdd.map((name) => addItemMutation.mutateAsync(name)),
      ...toRemove.map(([, id]) => removeItemMutation.mutateAsync(id)),
    ]);
  }

  const roomName =
    jobDetailQuery.data?.rooms.find((r) => r.id === roomId)?.name ?? null;

  const firstName = jobDetailQuery.data?.insured_first_name ?? null;
  const lastName = jobDetailQuery.data?.insured_last_name ?? null;
  const insuredName = [firstName, lastName].filter(Boolean).join(' ') || null;

  const items: RoomViewItem[] = (lineItemsQuery.data ?? [])
    .filter((li) => roomId in li.item_data)
    .map((li) => ({
      lineItemId: li.id,
      itemName: li.item_name,
      // Spread over EMPTY_VALUE so rows written before a shape change (e.g.
      // missing `selections`) still satisfy LineItemValue.
      value: { ...EMPTY_VALUE, ...li.item_data[roomId] },
    }));

  const selectedItemNames = items.map((item) => item.itemName);

  return {
    roomName,
    insuredName,
    items,
    selectedItemNames,
    isLoading: lineItemsQuery.isLoading || jobDetailQuery.isLoading,
    error: lineItemsQuery.error ?? jobDetailQuery.error,
    saveValue,
    isSaving: saveMutation.isPending,
    confirmSelection,
    addItem: addItemMutation.mutateAsync,
    removeItem: removeItemMutation.mutateAsync,
    deleteRoom: deleteRoomMutation.mutateAsync,
    isDeletingRoom: deleteRoomMutation.isPending,
  };
}
