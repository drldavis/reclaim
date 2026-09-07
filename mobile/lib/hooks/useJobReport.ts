import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Linking, Alert } from 'react-native';
import { ApiError, AuthError, useApiClient } from '../api';
import { resolveDeviceTimeZone } from '../dates';
import type { JobReport, JobReportStatus } from '../jobReport';
import { logger } from '../logger';

export const jobReportQueryKey = (jobId: string) =>
  ['jobs', jobId, 'job-report'] as const;
export const jobReportStatusQueryKey = (jobId: string) =>
  ['jobs', jobId, 'job-report-status'] as const;

function showJobReportError(action: 'generate' | 'view', error: unknown) {
  if (error instanceof AuthError) return;

  logger.error(`failed to ${action} Job Report`, error);
  if (action === 'generate') {
    const message =
      error instanceof ApiError && error.status === 409
        ? 'Photo uploads are still in progress. Wait for them to finish and try again.'
        : 'The Job Report couldn’t be generated. Please try again.';
    Alert.alert('Job Report Not Generated', message);
    return;
  }
  Alert.alert('Job Report Couldn’t Open', 'The current Job Report couldn’t be opened. Please try again.');
}

export function useJobReport(jobId: string) {
  const api = useApiClient();
  const queryClient = useQueryClient();

  const reportQuery = useQuery<JobReport | null>({
    queryKey: jobReportQueryKey(jobId),
    queryFn: async () => {
      try {
        return await api.get<JobReport>(`/jobs/${jobId}/job-report`);
      } catch (error) {
        if (error instanceof ApiError && error.status === 404) return null;
        throw error;
      }
    },
    enabled: !!jobId,
  });

  const statusQuery = useQuery<JobReportStatus>({
    queryKey: jobReportStatusQueryKey(jobId),
    queryFn: () => api.get<JobReportStatus>(`/jobs/${jobId}/job-report/status`),
    enabled: !!jobId,
    refetchInterval: (query) =>
      (query.state.data?.pending_count ?? 0) > 0 ? 2_000 : false,
  });

  const generateMutation = useMutation({
    mutationFn: () =>
      api.post<JobReport>(`/jobs/${jobId}/job-report`, {
        time_zone: resolveDeviceTimeZone(),
      }),
    onSuccess: (report) => {
      queryClient.setQueryData(jobReportQueryKey(jobId), report);
    },
    onError: (error) => {
      showJobReportError('generate', error);
      void statusQuery.refetch();
    },
    meta: { handlesErrorLocally: true },
  });

  const viewMutation = useMutation({
    mutationFn: async () => {
      const report = await api.get<JobReport>(`/jobs/${jobId}/job-report`);
      await Linking.openURL(report.url);
      return report;
    },
    onSuccess: (report) => {
      queryClient.setQueryData(jobReportQueryKey(jobId), report);
    },
    onError: (error) => showJobReportError('view', error),
    meta: { handlesErrorLocally: true },
  });

  return {
    report: reportQuery.data ?? null,
    isLoading: reportQuery.isLoading || statusQuery.isLoading,
    hasLoadError: !!(reportQuery.error ?? statusQuery.error),
    photoCount: statusQuery.data?.photo_count ?? 0,
    pendingCount: statusQuery.data?.pending_count ?? 0,
    generate: generateMutation.mutate,
    isGenerating: generateMutation.isPending,
    view: viewMutation.mutate,
    isViewing: viewMutation.isPending,
    retryLoad: () => {
      void Promise.all([reportQuery.refetch(), statusQuery.refetch()]);
    },
  };
}
