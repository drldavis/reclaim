import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useApiClient } from '../api';
import type { HumidityReading, HumidityReadingRequest } from '../humidityReadings';
import { humidityReadingsQueryKey } from './useHumidityReadings';

export function useCreateHumidityReading(jobId: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (request: HumidityReadingRequest) =>
      api.post<HumidityReading>(`/jobs/${jobId}/humidity-readings`, request),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: humidityReadingsQueryKey(jobId), exact: true }),
    meta: { handlesErrorLocally: true },
  });
}
