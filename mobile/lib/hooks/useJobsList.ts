import {
  keepPreviousData,
  useInfiniteQuery,
  type InfiniteData,
  type QueryKey,
} from '@tanstack/react-query';
import { useApiClient } from '../api';

const PAGE_SIZE = 20;

type Job = {
  id: string;
  insured_first_name: string | null;
  insured_last_name: string | null;
  property_address: string | null;
  date_of_loss: string | null;
  status: 'active' | 'completed' | 'archived';
  rooms: Array<{ id: string; name: string }>;
};

export function useJobsList(search: string = '') {
  const api = useApiClient();

  const query = useInfiniteQuery<Job[], Error, InfiniteData<Job[]>, QueryKey, number>({
    queryKey: ['jobs', 'list', { search }],
    queryFn: ({ pageParam }) =>
      api.get<Job[]>(
        `/jobs?limit=${PAGE_SIZE}&offset=${pageParam}` +
          (search ? `&search=${encodeURIComponent(search)}` : ''),
      ),
    getNextPageParam: (lastPage, allPages) => {
      if (lastPage.length < PAGE_SIZE) return undefined;
      return allPages.flatMap((p) => p).length;
    },
    initialPageParam: 0,
    placeholderData: keepPreviousData,
  });

  const jobs = Array.from(
    new Map((query.data?.pages ?? []).flat().map((job) => [job.id, job])).values(),
  );

  return {
    jobs,
    isLoading: query.isLoading,
    error: query.error as Error | null,
    fetchNextPage: query.fetchNextPage,
    hasNextPage: query.hasNextPage ?? false,
    isFetchingNextPage: query.isFetchingNextPage,
  };
}
