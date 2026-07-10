import { Stack, useRouter } from 'expo-router';
import { useForm } from 'react-hook-form';
import { KeyboardAvoidingView, Platform, Pressable, ScrollView } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { zodResolver } from '@hookform/resolvers/zod';
import { useCreateJob } from '../../../lib/hooks/useCreateJob';
import { BackButton, Text } from '../../../components/ui';
import { JobForm } from '../../../components/JobForm';
import {
  emptyJobFormValues,
  jobFormSchema,
  JobFormValues,
} from '../../../lib/jobFormSchema';

const headerActionStyle = {
  alignItems: 'center' as const,
  justifyContent: 'center' as const,
  minWidth: 80,
  paddingHorizontal: 8,
};

export default function NewJobScreen() {
  const router = useRouter();
  const { bottom } = useSafeAreaInsets();
  const { mutateAsync: createJob } = useCreateJob();

  const {
    control,
    handleSubmit,
    formState: { isSubmitting },
  } = useForm<JobFormValues>({
    mode: 'onChange',
    resolver: zodResolver(jobFormSchema),
    defaultValues: emptyJobFormValues,
  });

  const onSubmit = async (values: JobFormValues) => {
    try {
      const job = await createJob({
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
      router.replace(`/jobs/${job.id}`);
    } catch {
      // createJob is a TanStack mutation — failures are surfaced and logged by
      // the global mutation error handler. Swallow here so we don't navigate.
    }
  };

  return (
    <>
      <Stack.Screen
        options={{
          title: 'New Job',
          headerLeft: () => <BackButton to="/" label="Jobs" />,
          headerRight: () => (
            <Pressable
              onPress={handleSubmit(onSubmit)}
              disabled={isSubmitting}
              style={headerActionStyle}
            >
              <Text className="text-primary font-semibold text-body text-center">
                {isSubmitting ? 'Creating…' : 'Create'}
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
