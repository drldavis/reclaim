import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useApiClient } from '../api';

export type JobPdf = { url: string; generated_at: string };

export function useGenerateJobPdf(id: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => api.post<JobPdf>(`/jobs/${id}/pdf`, {}),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['jobs', id] });
    },
  });
}
