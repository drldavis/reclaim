import { useQuery } from '@tanstack/react-query';
import { useApiClient } from '../api';
import type { WaterCategory } from '../jobWaterCategory';

type Room = { id: string; name: string };

export type Job = {
  id: string;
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
  status: 'active' | 'completed' | 'archived';
  rooms: Room[];
  pdf_generated_at: string | null;
  water_category: WaterCategory | null;
};

export function useJobDetail(id: string) {
  const api = useApiClient();

  const query = useQuery<Job>({
    queryKey: ['jobs', id],
    queryFn: () => api.get<Job>(`/jobs/${id}`),
    enabled: !!id,
  });

  return {
    job: query.data ?? null,
    isLoading: query.isLoading,
    error: query.error as Error | null,
  };
}
