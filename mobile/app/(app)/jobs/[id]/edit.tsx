import { useLocalSearchParams } from 'expo-router';
import { useEffect } from 'react';
import { useForm, useFormState } from 'react-hook-form';
import { Alert, ActivityIndicator } from 'react-native';
import { useQueryClient } from '@tanstack/react-query';
import { zodResolver } from '@hookform/resolvers/zod';
import { useApiClient } from '../../../../lib/api';
import { logger } from '../../../../lib/logger';
import { useJobDetail } from '../../../../lib/hooks/useJobDetail';
import { JobFormScreen } from '../../../../components/JobFormScreen';
import {
  emptyJobFormValues,
  jobFormSchema,
  JobFormValues,
} from '../../../../lib/jobFormSchema';

export default function EditJobScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const { job, isLoading } = useJobDetail(id);
  const api = useApiClient();
  const queryClient = useQueryClient();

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

  if (isLoading) {
    return <ActivityIndicator size="large" className="flex-1" />;
  }

  return (
    <JobFormScreen
      title="Edit Job"
      fallbackBackButton={{ fallbackTo: `/jobs/${id}`, label: 'Job' }}
      submitLabel="Save"
      submittingLabel="Saving…"
      control={control}
      onSubmit={handleSubmit(onSubmit)}
      isSubmitting={isSubmitting}
      isSubmitDisabled={!isDirty}
    />
  );
}
