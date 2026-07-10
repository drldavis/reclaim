import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { Alert, ActivityIndicator, KeyboardAvoidingView, Platform, Pressable, ScrollView } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { useQueryClient } from '@tanstack/react-query';
import { zodResolver } from '@hookform/resolvers/zod';
import { useApiClient } from '../../../../lib/api';
import { logger } from '../../../../lib/logger';
import { useJobDetail } from '../../../../lib/hooks/useJobDetail';
import { BackButton, Text } from '../../../../components/ui';
import { JobForm } from '../../../../components/JobForm';
import {
  emptyJobFormValues,
  jobFormSchema,
  JobFormValues,
} from '../../../../lib/jobFormSchema';

const headerActionStyle = {
  alignItems: 'center' as const,
  justifyContent: 'center' as const,
  minWidth: 80,
  paddingHorizontal: 8,
};

export default function EditJobScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const { job, isLoading } = useJobDetail(id);
  const { bottom } = useSafeAreaInsets();
  const api = useApiClient();
  const queryClient = useQueryClient();
  const router = useRouter();

  const {
    control,
    handleSubmit,
    reset,
    trigger,
    formState: { isSubmitting },
  } = useForm<JobFormValues>({
    mode: 'onChange',
    resolver: zodResolver(jobFormSchema),
    defaultValues: emptyJobFormValues,
  });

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
      router.back();
    } catch (err) {
      logger.error('failed to save job', err);
      Alert.alert('Error', err instanceof Error ? err.message : 'Failed to save job.');
    }
  };

  if (isLoading) {
    return <ActivityIndicator size="large" className="flex-1" />;
  }

  return (
    <>
      <Stack.Screen
        options={{
          title: 'Edit Job',
          headerLeft: () => <BackButton to={`/jobs/${id}`} label="Job" />,
          headerRight: () => (
            <Pressable
              onPress={handleSubmit(onSubmit)}
              disabled={isSubmitting}
              style={headerActionStyle}
            >
              <Text className="text-primary font-semibold text-body text-center">
                {isSubmitting ? 'Saving…' : 'Save'}
              </Text>
            </Pressable>
          ),
        }}
      />
      <KeyboardAvoidingView
        className="flex-1 bg-background"
        behavior={Platform.OS === 'ios' ? 'padding' : undefined}
      >
        <ScrollView
          contentContainerClassName="px-4"
          contentContainerStyle={{ paddingBottom: bottom + 16 }}
          keyboardShouldPersistTaps="handled"
        >
          <JobForm control={control} onSubmit={handleSubmit(onSubmit)} />
        </ScrollView>
      </KeyboardAvoidingView>
    </>
  );
}
