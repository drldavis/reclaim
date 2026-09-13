import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useApiClient } from '../api';
import { moistureReadingsQueryKey } from './useMoistureReadings';

export function useDeleteMoistureReadingDay(jobId: string, roomId: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (loggedDate: string) =>
      api.del(`/jobs/${jobId}/rooms/${roomId}/moisture-readings/${loggedDate}`),
    onSuccess: () =>
      queryClient.invalidateQueries({
        queryKey: moistureReadingsQueryKey(jobId, roomId),
        exact: true,
      }),
    meta: { handlesErrorLocally: true },
  });
}
