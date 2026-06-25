import { useQuery } from '@tanstack/react-query';
import { useApiClient } from '../api';

type Me = { id: string; name: string; email: string; company: string };

export function useMe() {
  const api = useApiClient();
  const query = useQuery<Me>({
    queryKey: ['me'],
    queryFn: () => api.get<Me>('/me'),
  });
  return { me: query.data ?? null, isLoading: query.isLoading, error: query.error };
}
