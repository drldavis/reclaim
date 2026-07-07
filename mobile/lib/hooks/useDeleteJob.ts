import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useApiClient } from '../api';

export function useDeleteJob(id: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => api.del(`/jobs/${id}`),
    onSuccess: () => {
      // Non-exact: also sweeps ['jobs', id, 'line-items'] so nothing refetches
      // the deleted job and 404s.
      queryClient.removeQueries({ queryKey: ['jobs', id] });
      void queryClient.invalidateQueries({ queryKey: ['jobs'] });
    },
  });
}
