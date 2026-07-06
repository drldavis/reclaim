import { Stack, useRouter } from 'expo-router';
import { useRef } from 'react';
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
import { BackButton, Button, ListCard, Text } from '../../../components/ui';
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

const FIELD_ORDER: (keyof NewJobFormValues)[] = [
  'insuredFirstName',
  'insuredLastName',
  'insuredPhone',
  'insuredAddress',
  'dateOfLoss',
  'insuranceCompany',
  'claimNumber',
  'adjusterName',
  'adjusterPhone',
];

export default function NewJobScreen() {
  const router = useRouter();
  const t = useTheme();
  const { mutateAsync: createJob, isPending } = useCreateJob();
  const inputRefs = useRef<Partial<Record<keyof NewJobFormValues, TextInput | null>>>({});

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

  const focusNextField = (name: keyof NewJobFormValues) => {
    const nextName = FIELD_ORDER[FIELD_ORDER.indexOf(name) + 1];
    if (nextName) {
      inputRefs.current[nextName]?.focus();
    } else {
      handleSubmit(onSubmit)();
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
          <ListCard>
            <Controller
              control={control}
              name="insuredFirstName"
              render={({ field: { value, onChange, onBlur } }) => (
                <FormRow label="First Name">
                  <TextInput
                    ref={(ref) => { inputRefs.current.insuredFirstName = ref; }}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="Jane"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    autoCapitalize="words"
                    returnKeyType="next"
                    onSubmitEditing={() => focusNextField('insuredFirstName')}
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
                    ref={(ref) => { inputRefs.current.insuredLastName = ref; }}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="Smith"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    autoCapitalize="words"
                    returnKeyType="next"
                    onSubmitEditing={() => focusNextField('insuredLastName')}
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
                    ref={(ref) => { inputRefs.current.insuredPhone = ref; }}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="(555) 000-0000"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    keyboardType="phone-pad"
                    returnKeyType="next"
                    onSubmitEditing={() => focusNextField('insuredPhone')}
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
                    ref={(ref) => { inputRefs.current.insuredAddress = ref; }}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="123 Main St, City, ST"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    returnKeyType="next"
                    onSubmitEditing={() => focusNextField('insuredAddress')}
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
                    ref={(ref) => { inputRefs.current.dateOfLoss = ref; }}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="MM/DD/YYYY"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    keyboardType="numbers-and-punctuation"
                    returnKeyType="next"
                    onSubmitEditing={() => focusNextField('dateOfLoss')}
                  />
                </FormRow>
              )}
            />
          </ListCard>

          <Text className="text-micro font-semibold text-hint uppercase tracking-widest mt-6 mb-2">
            Insurance
          </Text>
          <ListCard>
            <Controller
              control={control}
              name="insuranceCompany"
              render={({ field: { value, onChange, onBlur } }) => (
                <FormRow label="Company">
                  <TextInput
                    ref={(ref) => { inputRefs.current.insuranceCompany = ref; }}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="Insurance Co."
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    returnKeyType="next"
                    onSubmitEditing={() => focusNextField('insuranceCompany')}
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
                    ref={(ref) => { inputRefs.current.claimNumber = ref; }}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="CL-2025-XXXXX"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    autoCapitalize="characters"
                    returnKeyType="next"
                    onSubmitEditing={() => focusNextField('claimNumber')}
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
                    ref={(ref) => { inputRefs.current.adjusterName = ref; }}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="Last, First"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    autoCapitalize="words"
                    returnKeyType="next"
                    onSubmitEditing={() => focusNextField('adjusterName')}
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
                    ref={(ref) => { inputRefs.current.adjusterPhone = ref; }}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="(555) 000-0000"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    keyboardType="phone-pad"
                    returnKeyType="done"
                    onSubmitEditing={() => focusNextField('adjusterPhone')}
                  />
                </FormRow>
              )}
            />
          </ListCard>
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
