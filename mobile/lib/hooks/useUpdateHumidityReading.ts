import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useApiClient } from '../api';
import type { HumidityReading, HumidityReadingRequest } from '../humidityReadings';
import { humidityReadingsQueryKey } from './useHumidityReadings';

type UpdateHumidityReadingInput = {
  readingId: string;
  request: HumidityReadingRequest;
};

export function useUpdateHumidityReading(jobId: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ readingId, request }: UpdateHumidityReadingInput) =>
      api.put<HumidityReading>(
        `/jobs/${jobId}/humidity-readings/${readingId}`,
        request,
      ),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: humidityReadingsQueryKey(jobId), exact: true }),
    meta: { handlesErrorLocally: true },
  });
}
