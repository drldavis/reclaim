import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useApiClient } from '../api';
import type { WaterCategory } from '../jobWaterCategory';
import type { Job } from './useJobDetail';

type WaterCategoryResponse = { water_category: WaterCategory | null };

export function useUpdateJobWaterCategory(jobId: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (waterCategory: WaterCategory | null) =>
      api.put<WaterCategoryResponse>(`/jobs/${jobId}/water-category`, {
        water_category: waterCategory,
      }),
    onMutate: () =>
      queryClient.cancelQueries({ queryKey: ['jobs', jobId] }),
    onSuccess: ({ water_category }) => {
      queryClient.setQueryData<Job>(['jobs', jobId], (current) =>
        current && { ...current, water_category },
      );
    },
    meta: { handlesErrorLocally: true },
  });
}
