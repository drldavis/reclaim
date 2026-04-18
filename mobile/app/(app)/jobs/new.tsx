import { Stack, useRouter } from 'expo-router';
import { Controller, useForm } from 'react-hook-form';
import { Alert, KeyboardAvoidingView, Platform, Pressable, ScrollView } from 'react-native';
import { useCreateJob } from '../../../lib/hooks/useCreateJob';
import { DateInput, Input, Text } from '../../../components/ui';

type NewJobFormValues = {
  insuredName: string;
  insuredPhone: string;
  insuredEmail: string;
  propertyAddress: string;
  dateOfLoss: string;
  dateStarted: string;
  insuranceCompany: string;
  policyNumber: string;
  claimNumber: string;
  adjusterName: string;
  adjusterPhone: string;
};

export default function NewJobScreen() {
  const router = useRouter();
  const { mutateAsync: createJob, isPending } = useCreateJob();

  const {
    control,
    handleSubmit,
    formState: { isSubmitting },
  } = useForm<NewJobFormValues>({
    mode: 'onChange',
    defaultValues: {
      insuredName: '',
      insuredPhone: '',
      insuredEmail: '',
      propertyAddress: '',
      dateOfLoss: '',
      dateStarted: '',
      insuranceCompany: '',
      policyNumber: '',
      claimNumber: '',
      adjusterName: '',
      adjusterPhone: '',
    },
  });

  const onSubmit = async (values: NewJobFormValues) => {
    try {
      const job = await createJob({
        insured_name: values.insuredName || null,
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
    } catch (err) {
      Alert.alert('Error', err instanceof Error ? err.message : 'Failed to create job.');
    }
  };

  return (
    <>
      <Stack.Screen
        options={{
          title: 'New Job',
          headerRight: () => (
            <Pressable
              onPress={handleSubmit(onSubmit)}
              disabled={isSubmitting || isPending}
              style={{ paddingHorizontal: 16 }}
            >
              <Text className="text-primary font-semibold text-base">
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
        className="flex-1"
        contentContainerStyle={{ padding: 16, paddingBottom: 16 }}
        keyboardShouldPersistTaps="handled"
      >
        {/* Insured */}
        <Text className="text-xs font-semibold text-hint uppercase tracking-widest mt-6 mb-2">
          Insured
        </Text>

        <Controller
          control={control}
          name="insuredName"
          rules={{ required: 'Job name is required' }}
          render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
            <Input
              label="Name"
              required
              value={value}
              onChangeText={onChange}
              onBlur={onBlur}
              error={error?.message}
            />
          )}
        />

        <Controller
          control={control}
          name="insuredPhone"
          render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
            <Input
              label="Phone"
              value={value}
              onChangeText={onChange}
              onBlur={onBlur}
              keyboardType="phone-pad"
              error={error?.message}
            />
          )}
        />

        <Controller
          control={control}
          name="insuredEmail"
          render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
            <Input
              label="Email"
              value={value}
              onChangeText={onChange}
              onBlur={onBlur}
              keyboardType="email-address"
              error={error?.message}
            />
          )}
        />

        <Controller
          control={control}
          name="propertyAddress"
          render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
            <Input
              label="Property Address"
              value={value}
              onChangeText={onChange}
              onBlur={onBlur}
              error={error?.message}
            />
          )}
        />

        {/* Dates */}
        <Text className="text-xs font-semibold text-hint uppercase tracking-widest mt-6 mb-2">
          Dates
        </Text>

        <Controller
          control={control}
          name="dateOfLoss"
          render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
            <DateInput
              label="Date of Loss"
              value={value}
              onChange={onChange}
              onBlur={onBlur}
              error={error?.message}
            />
          )}
        />

        <Controller
          control={control}
          name="dateStarted"
          render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
            <DateInput
              label="Date Started"
              value={value}
              onChange={onChange}
              onBlur={onBlur}
              error={error?.message}
            />
          )}
        />

        {/* Insurance */}
        <Text className="text-xs font-semibold text-hint uppercase tracking-widest mt-6 mb-2">
          Insurance
        </Text>

        <Controller
          control={control}
          name="insuranceCompany"
          render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
            <Input
              label="Insurance Company"
              value={value}
              onChangeText={onChange}
              onBlur={onBlur}
              error={error?.message}
            />
          )}
        />

        <Controller
          control={control}
          name="policyNumber"
          render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
            <Input
              label="Policy Number"
              value={value}
              onChangeText={onChange}
              onBlur={onBlur}
              error={error?.message}
            />
          )}
        />

        <Controller
          control={control}
          name="claimNumber"
          render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
            <Input
              label="Claim Number"
              value={value}
              onChangeText={onChange}
              onBlur={onBlur}
              error={error?.message}
            />
          )}
        />

        {/* Adjuster */}
        <Text className="text-xs font-semibold text-hint uppercase tracking-widest mt-6 mb-2">
          Adjuster
        </Text>

        <Controller
          control={control}
          name="adjusterName"
          render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
            <Input
              label="Adjuster Name"
              value={value}
              onChangeText={onChange}
              onBlur={onBlur}
              error={error?.message}
            />
          )}
        />

        <Controller
          control={control}
          name="adjusterPhone"
          render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
            <Input
              label="Adjuster Phone"
              value={value}
              onChangeText={onChange}
              onBlur={onBlur}
              keyboardType="phone-pad"
              error={error?.message}
            />
          )}
        />

      </ScrollView>
    </KeyboardAvoidingView>
    </>
  );
}
