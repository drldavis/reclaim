import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useApiClient } from '../api';

export function useDeleteJob() {
  const api = useApiClient();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (jobId: string) => api.del(`/jobs/${jobId}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['jobs'] });
    },
  });
}
