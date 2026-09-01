import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useApiClient } from '../api';
import { humidityReadingsQueryKey } from './useHumidityReadings';

export function useDeleteHumidityReading(jobId: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (readingId: string) =>
      api.del(`/jobs/${jobId}/humidity-readings/${readingId}`),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: humidityReadingsQueryKey(jobId), exact: true }),
    meta: { handlesErrorLocally: true },
  });
}
