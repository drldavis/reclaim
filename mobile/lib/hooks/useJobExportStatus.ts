import { useQuery } from '@tanstack/react-query';
import { useApiClient } from '../api';

export type JobExportStatus = {
  photo_count: number;
  pending_count: number;
};

// Tracks export-ready and in-flight photo counts. The screen uses the ready
// count for gating and size warnings, then forces a refresh for dialog wording
// only after the export endpoint reports that uploads are pending.
export function useJobExportStatus(jobId: string) {
  const api = useApiClient();

  return useQuery<JobExportStatus>({
    queryKey: ['jobs', jobId, 'export-status'],
    queryFn: () => api.get(`/jobs/${jobId}/images/export-status`),
    enabled: !!jobId,
  });
}
