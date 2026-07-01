import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useRef, useState } from 'react';
import { useApiClient } from '../api';

type LineItem = {
  id: string;
  item_name: string;
  quantities: Record<string, string>;
};

type JobDetail = {
  insured_first_name: string | null;
  insured_last_name: string | null;
  rooms: { id: string; name: string }[];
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

  const addItemMutation = useMutation({
    mutationFn: (itemName: string) =>
      api.post(`/jobs/${jobId}/line-items`, {
        item_name: itemName,
        quantities: { [roomId]: '' },
      }),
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
    },
  });

  const [savingIds, setSavingIds] = useState<Record<string, boolean>>({});

  function updateQuantity(lineItemId: string, value: string) {
    setLocalQuantities((prev) => ({ ...prev, [lineItemId]: value }));
    dirtyRef.current.add(lineItemId);
  }

  async function saveQuantity(lineItemId: string) {
    if (!dirtyRef.current.has(lineItemId)) return;

    const quantity = localQuantities[lineItemId] ?? '';
    const lineItem = (lineItemsQuery.data ?? []).find((li) => li.id === lineItemId);
    const isJobLevel = lineItem
      ? 'job' in lineItem.quantities && !(roomId in lineItem.quantities)
      : false;
    const quantityKey = isJobLevel ? 'job' : roomId;

    setSavingIds((prev) => ({ ...prev, [lineItemId]: true }));
    try {
      await saveMutation.mutateAsync({ lineItemId, quantity, quantityKey });
      dirtyRef.current.delete(lineItemId);
    } catch {
      // Surfaced and logged by the global mutation error handler. Keep the row
      // marked dirty so the value isn't lost and the user can retry.
    } finally {
      setSavingIds((prev) => ({ ...prev, [lineItemId]: false }));
    }
  }

  async function confirmSelection(selectedNames: string[]) {
    const allItems = lineItemsQuery.data ?? [];
    const currentByName = new Map(
      allItems.filter((li) => roomId in li.quantities).map((li) => [li.item_name, li.id]),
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

  const selectedItemNames = (lineItemsQuery.data ?? [])
    .filter((li) => roomId in li.quantities)
    .map((li) => li.item_name);

  return {
    roomName,
    insuredName,
    items,
    selectedItemNames,
    isLoading: lineItemsQuery.isLoading || jobDetailQuery.isLoading,
    error: lineItemsQuery.error ?? jobDetailQuery.error,
    updateQuantity,
    saveQuantity,
    confirmSelection,
    addItem: addItemMutation.mutateAsync,
    removeItem: removeItemMutation.mutateAsync,
    deleteRoom: deleteRoomMutation.mutateAsync,
    isDeletingRoom: deleteRoomMutation.isPending,
    isSavingById: savingIds,
  };
}
