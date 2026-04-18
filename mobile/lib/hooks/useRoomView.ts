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
    } finally {
      setSavingIds((prev) => ({ ...prev, [lineItemId]: false }));
    }
  }

  const roomName =
    jobDetailQuery.data?.rooms.find((r) => r.id === roomId)?.name ?? null;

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
