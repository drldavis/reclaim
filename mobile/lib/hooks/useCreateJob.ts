import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useApiClient } from '../api';

type CreateJobPayload = {
  insured_first_name: string | null;
  insured_last_name: string | null;
  insured_phone: string | null;
  insured_email: string | null;
  property_address: string | null;
  date_of_loss: string | null;
  date_started: string | null;
  insurance_company: string | null;
  policy_number: string | null;
  claim_number: string | null;
  adjuster_name: string | null;
  adjuster_phone: string | null;
};

type CreatedJob = { id: string };

export function useCreateJob() {
  const api = useApiClient();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateJobPayload) => api.post<CreatedJob>('/jobs', payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['jobs'] });
    },
  });
}
