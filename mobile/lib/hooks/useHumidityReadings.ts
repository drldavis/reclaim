import { useQuery } from '@tanstack/react-query';
import { useApiClient } from '../api';
import type { HumidityReadings } from '../humidityReadings';

export const humidityReadingsQueryKey = (jobId: string) =>
  ['jobs', jobId, 'humidity-readings'] as const;

export function useHumidityReadings(jobId: string) {
  const api = useApiClient();

  return useQuery<HumidityReadings>({
    queryKey: humidityReadingsQueryKey(jobId),
    queryFn: () => api.get<HumidityReadings>(`/jobs/${jobId}/humidity-readings`),
    enabled: !!jobId,
  });
}
