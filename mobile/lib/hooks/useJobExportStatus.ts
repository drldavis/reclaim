import { useQuery } from '@tanstack/react-query';
import { useApiClient } from '../api';

export type JobExportStatus = {
  photo_count: number;
  pending_count: number;
};

export function useJobExportStatus(jobId: string) {
  const api = useApiClient();

  return useQuery<JobExportStatus>({
    queryKey: ['jobs', jobId, 'export-status'],
    queryFn: () => api.get(`/jobs/${jobId}/images/export-status`),
    enabled: !!jobId,
  });
}
