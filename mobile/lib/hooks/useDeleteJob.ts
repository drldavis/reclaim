import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useApiClient } from '../api';

export function useDeleteJob(id: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => api.del(`/jobs/${id}`),
    onSuccess: () => {
      // The deleted job's own cache entries are deliberately left alone rather
      // than removed. Delete is triggered from a screen that is still mounted
      // on this job (and, from the edit screen, with the job detail screen
      // still mounted beneath it), and dropping data that a mounted screen
      // needs makes that screen refetch it immediately — a GET for a row that
      // no longer exists, retried twice. Leaving the entries to age out via
      // gcTime is what actually keeps them from being requested again.
      //
      // Exact for the same reason: a prefix match would sweep in ['jobs', id]
      // and its children and refetch them on those same mounted screens.
      void queryClient.invalidateQueries({ queryKey: ['jobs'], exact: true });
    },
  });
}
