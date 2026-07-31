import { useLocalSearchParams, useRouter } from 'expo-router';
import { useEffect } from 'react';
import { useForm, useFormState } from 'react-hook-form';
import { Alert, ActivityIndicator, View } from 'react-native';
import { useQueryClient } from '@tanstack/react-query';
import { zodResolver } from '@hookform/resolvers/zod';
import { useApiClient } from '../../../../lib/api';
import { logger } from '../../../../lib/logger';
import { useJobDetail } from '../../../../lib/hooks/useJobDetail';
import { useDeleteJob } from '../../../../lib/hooks/useDeleteJob';
import { useJobLineItemSummary } from '../../../../lib/hooks/useJobLineItemSummary';
import { JobFormScreen } from '../../../../components/JobFormScreen';
import { Button } from '../../../../components/ui';
import {
  emptyJobFormValues,
  jobFormSchema,
  JobFormValues,
} from '../../../../lib/jobFormSchema';

export default function EditJobScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const { job, isLoading } = useJobDetail(id);
  const { totalLineItems } = useJobLineItemSummary(id);
  const deleteJob = useDeleteJob(id);
  const api = useApiClient();
  const queryClient = useQueryClient();
  const router = useRouter();

  const {
    control,
    handleSubmit,
    reset,
    trigger,
  } = useForm<JobFormValues>({
    mode: 'onChange',
    resolver: zodResolver(jobFormSchema),
    defaultValues: emptyJobFormValues,
  });
  const { isDirty, isSubmitting } = useFormState({ control });

  useEffect(() => {
    if (!job) return;
    reset({
      insuredFirstName: job.insured_first_name ?? '',
      insuredLastName: job.insured_last_name ?? '',
      insuredPhone: job.insured_phone ?? '',
      insuredEmail: job.insured_email ?? '',
      propertyAddress: job.property_address ?? '',
      dateOfLoss: job.date_of_loss ?? '',
      dateStarted: job.date_started ?? '',
      insuranceCompany: job.insurance_company ?? '',
      policyNumber: job.policy_number ?? '',
      claimNumber: job.claim_number ?? '',
      adjusterName: job.adjuster_name ?? '',
      adjusterPhone: job.adjuster_phone ?? '',
    });
    void trigger();
  }, [job, reset, trigger]);

  const onSubmit = async (values: JobFormValues) => {
    try {
      await api.patch(`/jobs/${id}`, {
        insured_first_name: values.insuredFirstName || null,
        insured_last_name: values.insuredLastName || null,
        insured_phone: values.insuredPhone || null,
        insured_email: values.insuredEmail || null,
        property_address: values.propertyAddress || null,
        date_of_loss: values.dateOfLoss || null,
        date_started: values.dateStarted || null,
        insurance_company: values.insuranceCompany || null,
        policy_number: values.policyNumber || null,
        claim_number: values.claimNumber || null,
        adjuster_name: values.adjusterName || null,
        adjuster_phone: values.adjusterPhone || null,
      });
      await queryClient.invalidateQueries({ queryKey: ['jobs'] });
      reset(values);
    } catch (err) {
      logger.error('failed to save job', err);
      Alert.alert('Error', err instanceof Error ? err.message : 'Failed to save job.');
    }
  };

  function handleDeleteJob() {
    if (!job) return;
    const name =
      [job.insured_first_name, job.insured_last_name]
        .filter(Boolean)
        .join(' ') || '(No name)';
    const rooms = job.rooms.length;
    const stakes =
      rooms === 0 && totalLineItems === 0
        ? ''
        : ` ${rooms} room${rooms === 1 ? '' : 's'} and ${totalLineItems} line item${totalLineItems === 1 ? '' : 's'} will be deleted.`;
    Alert.alert(
      'Delete Job',
      `Permanently delete "${name}"?${stakes} This cannot be undone.`,
      [
        { text: 'Cancel', style: 'cancel' },
        {
          text: 'Delete',
          style: 'destructive',
          onPress: async () => {
            try {
              await deleteJob.mutateAsync();
              router.replace('/');
            } catch {
              // Global mutation error handler surfaces the failure; swallow
              // here so we stay on the screen instead of navigating back.
            }
          },
        },
      ],
    );
  }

  if (isLoading) {
    return <ActivityIndicator size="large" className="flex-1" />;
  }

  return (
    <JobFormScreen
      title="Edit Job"
      backFallbackHref={`/jobs/${id}`}
      backLabel="Job"
      submitLabel="Save"
      submittingLabel="Saving…"
      control={control}
      onSubmit={handleSubmit(onSubmit)}
      isSubmitting={isSubmitting}
      isSubmitDisabled={!isDirty}
      footer={
        <View className="mt-10">
          <Button
            variant="destructive"
            loading={deleteJob.isPending}
            onPress={handleDeleteJob}
          >
            Delete Job
          </Button>
        </View>
      }
    />
  );
}
