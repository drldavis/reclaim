import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useApiClient } from '../api';
import type { Job } from './useJobDetail';

type UpdateJobPayload = {
  insured_first_name?: string | null;
  insured_last_name?: string | null;
  insured_phone?: string | null;
  insured_email?: string | null;
  property_address?: string | null;
  date_of_loss?: string | null;
  date_started?: string | null;
  insurance_company?: string | null;
  policy_number?: string | null;
  claim_number?: string | null;
  adjuster_name?: string | null;
  adjuster_phone?: string | null;
  status?: 'active' | 'completed' | 'archived';
};

export function useUpdateJob(id: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (payload: UpdateJobPayload) =>
      api.patch<Job>(`/jobs/${id}`, payload),
    onMutate: async (payload) => {
      await queryClient.cancelQueries({ queryKey: ['jobs', id] });
      const previousJob = queryClient.getQueryData<Job>(['jobs', id]);
      if (previousJob) {
        queryClient.setQueryData<Job>(['jobs', id], { ...previousJob, ...payload });
      }
      return { previousJob };
    },
    onError: (_err, _payload, context) => {
      if (context?.previousJob) {
        queryClient.setQueryData(['jobs', id], context.previousJob);
      }
    },
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: ['jobs'] });
      void queryClient.invalidateQueries({ queryKey: ['jobs', id] });
    },
  });
}
