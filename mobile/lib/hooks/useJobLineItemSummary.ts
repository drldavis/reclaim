import { useQuery } from '@tanstack/react-query';
import { useApiClient } from '../api';
import type { LineItemValue } from './useRoomView';

type LineItem = {
  id: string;
  job_id: string;
  item_name: string;
  item_data: Record<string, LineItemValue>;
};

export type JobLevelItem = {
  id: string;
  name: string;
  quantity: string;
};

export function useJobLineItemSummary(jobId: string) {
  const api = useApiClient();

  const query = useQuery<LineItem[]>({
    queryKey: ['jobs', jobId, 'line-items'],
    queryFn: () => api.get<LineItem[]>(`/jobs/${jobId}/line-items`),
    enabled: !!jobId,
  });

  const itemSelectedByRoom: Record<string, number> = {};
  for (const item of query.data ?? []) {
    for (const roomId of Object.keys(item.item_data)) {
      if (roomId === 'job') continue;
      itemSelectedByRoom[roomId] = (itemSelectedByRoom[roomId] ?? 0) + 1;
    }
  }

  const jobLevelItems: JobLevelItem[] = (query.data ?? [])
    .filter((li) => 'job' in li.item_data)
    .map((li) => ({
      id: li.id,
      name: li.item_name,
      quantity: li.item_data['job']?.count ?? '',
    }));

  return {
    itemSelectedByRoom,
    totalLineItems: (query.data ?? []).length,
    jobLevelItems,
    isLoading: query.isLoading,
    error: query.error,
  };
}
