import { Stack, useRouter } from 'expo-router';
import { Controller, useForm } from 'react-hook-form';
import {
  KeyboardAvoidingView,
  Platform,
  ScrollView,
  TextInput,
  TextInputProps,
  View,
} from 'react-native';
import { useCreateJob } from '../../../lib/hooks/useCreateJob';
import { BackButton, Button, Text } from '../../../components/ui';
import { useTheme } from '../../../lib/theme-context';

type NewJobFormValues = {
  insuredFirstName: string;
  insuredLastName: string;
  insuredPhone: string;
  insuredAddress: string;
  dateOfLoss: string;
  insuranceCompany: string;
  claimNumber: string;
  adjusterName: string;
  adjusterPhone: string;
};

function FormRow({
  label,
  last = false,
  children,
}: {
  label: string;
  last?: boolean;
  children: React.ReactNode;
}) {
  return (
    <View className={`flex-row items-center px-4 py-3 ${last ? '' : 'border-b border-border'}`}>
      <Text className="text-body text-hint w-28">{label}</Text>
      <View className="flex-1">{children}</View>
    </View>
  );
}

export default function NewJobScreen() {
  const router = useRouter();
  const t = useTheme();
  const { mutateAsync: createJob, isPending } = useCreateJob();

  const {
    control,
    handleSubmit,
    formState: { isSubmitting },
  } = useForm<NewJobFormValues>({
    defaultValues: {
      insuredFirstName: '',
      insuredLastName: '',
      insuredPhone: '',
      insuredAddress: '',
      dateOfLoss: '',
      insuranceCompany: '',
      claimNumber: '',
      adjusterName: '',
      adjusterPhone: '',
    },
  });

  const onSubmit = async (values: NewJobFormValues) => {
    try {
      const job = await createJob({
        insured_first_name: values.insuredFirstName || null,
        insured_last_name: values.insuredLastName || null,
        insured_phone: values.insuredPhone || null,
        insured_email: null,
        property_address: values.insuredAddress || null,
        date_of_loss: values.dateOfLoss || null,
        date_started: null,
        insurance_company: values.insuranceCompany || null,
        policy_number: null,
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

  const inputStyle: TextInputProps['style'] = {
    flex: 1,
    color: t.foreground,
    fontSize: 16,
  };

  return (
    <>
      <Stack.Screen options={{ title: 'New Job', headerLeft: () => <BackButton to="/" label="Jobs" />, headerRight: undefined }} />
      <KeyboardAvoidingView
        className="flex-1 bg-background"
        behavior={Platform.OS === 'ios' ? 'padding' : undefined}
      >
        <ScrollView
          className="flex-1"
          contentContainerStyle={{ padding: 16, paddingBottom: 16 }}
          keyboardShouldPersistTaps="handled"
        >
          <Text className="text-micro font-semibold text-hint uppercase tracking-widest mt-4 mb-2">
            Insured
          </Text>
          <View className="rounded-2xl border border-border bg-card overflow-hidden">
            <Controller
              control={control}
              name="insuredFirstName"
              render={({ field: { value, onChange, onBlur } }) => (
                <FormRow label="First Name">
                  <TextInput
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="Jane"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    autoCapitalize="words"
                  />
                </FormRow>
              )}
            />
            <Controller
              control={control}
              name="insuredLastName"
              render={({ field: { value, onChange, onBlur } }) => (
                <FormRow label="Last Name">
                  <TextInput
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="Smith"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    autoCapitalize="words"
                  />
                </FormRow>
              )}
            />
            <Controller
              control={control}
              name="insuredPhone"
              render={({ field: { value, onChange, onBlur } }) => (
                <FormRow label="Phone">
                  <TextInput
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="(555) 000-0000"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    keyboardType="phone-pad"
                  />
                </FormRow>
              )}
            />
            <Controller
              control={control}
              name="insuredAddress"
              render={({ field: { value, onChange, onBlur } }) => (
                <FormRow label="Address">
                  <TextInput
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="123 Main St, City, ST"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                  />
                </FormRow>
              )}
            />
            <Controller
              control={control}
              name="dateOfLoss"
              render={({ field: { value, onChange, onBlur } }) => (
                <FormRow label="Date of Loss" last>
                  <TextInput
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="MM/DD/YYYY"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    keyboardType="numbers-and-punctuation"
                  />
                </FormRow>
              )}
            />
          </View>

          <Text className="text-micro font-semibold text-hint uppercase tracking-widest mt-6 mb-2">
            Insurance
          </Text>
          <View className="rounded-2xl border border-border bg-card overflow-hidden">
            <Controller
              control={control}
              name="insuranceCompany"
              render={({ field: { value, onChange, onBlur } }) => (
                <FormRow label="Company">
                  <TextInput
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="Insurance Co."
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                  />
                </FormRow>
              )}
            />
            <Controller
              control={control}
              name="claimNumber"
              render={({ field: { value, onChange, onBlur } }) => (
                <FormRow label="Claim #">
                  <TextInput
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="CL-2025-XXXXX"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    autoCapitalize="characters"
                  />
                </FormRow>
              )}
            />
            <Controller
              control={control}
              name="adjusterName"
              render={({ field: { value, onChange, onBlur } }) => (
                <FormRow label="Adjuster">
                  <TextInput
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="Last, First"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    autoCapitalize="words"
                  />
                </FormRow>
              )}
            />
            <Controller
              control={control}
              name="adjusterPhone"
              render={({ field: { value, onChange, onBlur } }) => (
                <FormRow label="Adj. Phone" last>
                  <TextInput
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="(555) 000-0000"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    keyboardType="phone-pad"
                  />
                </FormRow>
              )}
            />
          </View>
        </ScrollView>

        <View className="px-4 pb-8 gap-3">
          <Button
            size="lg"
            loading={isSubmitting || isPending}
            onPress={handleSubmit(onSubmit)}
          >
            Create Job
          </Button>
          <Button variant="ghost" onPress={() => router.back()}>
            Cancel
          </Button>
        </View>
      </KeyboardAvoidingView>
    </>
  );
}
