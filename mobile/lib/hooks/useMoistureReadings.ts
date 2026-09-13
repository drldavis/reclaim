import { useQuery } from '@tanstack/react-query';
import { useApiClient } from '../api';
import type { MoistureReadingHistory } from '../moistureReadings';

export const moistureReadingsQueryKey = (jobId: string, roomId: string) =>
  ['jobs', jobId, 'rooms', roomId, 'moisture-readings'] as const;

export function useMoistureReadings(jobId: string, roomId: string) {
  const api = useApiClient();

  return useQuery<MoistureReadingHistory>({
    queryKey: moistureReadingsQueryKey(jobId, roomId),
    queryFn: () =>
      api.get<MoistureReadingHistory>(
        `/jobs/${jobId}/rooms/${roomId}/moisture-readings`,
      ),
    enabled: !!jobId && !!roomId,
  });
}
