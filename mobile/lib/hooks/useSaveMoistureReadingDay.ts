import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useApiClient } from '../api';
import type { MoistureReadingDay, MoistureReadingDayRequest } from '../moistureReadings';
import { moistureReadingsQueryKey } from './useMoistureReadings';

type SaveMoistureReadingDayInput = {
  loggedDate: string;
  request: MoistureReadingDayRequest;
};

export function useSaveMoistureReadingDay(jobId: string, roomId: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ loggedDate, request }: SaveMoistureReadingDayInput) =>
      api.put<MoistureReadingDay>(
        `/jobs/${jobId}/rooms/${roomId}/moisture-readings/${loggedDate}`,
        request,
      ),
    onSuccess: () =>
      queryClient.invalidateQueries({
        queryKey: moistureReadingsQueryKey(jobId, roomId),
        exact: true,
      }),
    meta: { handlesErrorLocally: true },
  });
}
