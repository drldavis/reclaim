import { Stack, useRouter } from 'expo-router';
import { useState } from 'react';
import { Controller, useForm } from 'react-hook-form';
import {
  KeyboardAvoidingView,
  Platform,
  Pressable,
  ScrollView,
  TextInput,
  TextInputProps,
  View,
} from 'react-native';
import DateTimePicker, { DateTimePickerEvent } from '@react-native-community/datetimepicker';
import { zodResolver } from '@hookform/resolvers/zod';
import { useCreateJob } from '../../../lib/hooks/useCreateJob';
import { BackButton, Button, ListCard, Text } from '../../../components/ui';
import { useFieldFocus } from '../../../lib/useFieldFocus';
import { useTheme } from '../../../lib/theme-context';
import {
  emptyJobFormValues,
  jobFormSchema,
  JobFormValues,
} from '../../../lib/jobFormSchema';

function formatDisplayDate(isoString: string): string {
  if (!isoString) return '';
  const [year, month, day] = isoString.split('-').map(Number);
  const date = new Date(year, month - 1, day);
  return date.toLocaleDateString('en-US', { year: 'numeric', month: 'long', day: 'numeric' });
}

function parsePickerDate(isoString: string): Date {
  if (!isoString) return new Date();
  const [year, month, day] = isoString.split('-').map(Number);
  return new Date(year, month - 1, day);
}

function FormRow({
  label,
  last = false,
  error,
  required = false,
  children,
}: {
  label: string;
  last?: boolean;
  error?: string;
  required?: boolean;
  children: React.ReactNode;
}) {
  return (
    <View className={last ? '' : 'border-b border-border'}>
      <View className="flex-row items-center px-4 py-3">
        <Text className={`text-body w-28 ${error ? 'text-destructive' : 'text-hint'}`}>
          {label}
          {required && <Text className="text-destructive"> *</Text>}
        </Text>
        <View className="flex-1">{children}</View>
      </View>
      {error ? (
        <Text className="text-caption text-destructive px-4 pb-2">{error}</Text>
      ) : null}
    </View>
  );
}

export default function NewJobScreen() {
  const router = useRouter();
  const t = useTheme();
  const { mutateAsync: createJob, isPending } = useCreateJob();
  const { registerRef, focusField } = useFieldFocus<keyof JobFormValues>();
  const [showDatePicker, setShowDatePicker] = useState(false);

  const {
    control,
    handleSubmit,
    formState: { isSubmitting },
  } = useForm<JobFormValues>({
    resolver: zodResolver(jobFormSchema),
    defaultValues: emptyJobFormValues,
  });

  const onSubmit = async (values: JobFormValues) => {
    try {
      const job = await createJob({
        insured_first_name: values.insuredFirstName || null,
        insured_last_name: values.insuredLastName || null,
        insured_phone: values.insuredPhone || null,
        insured_email: null,
        property_address: values.propertyAddress || null,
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
          <ListCard>
            <Controller
              control={control}
              name="insuredFirstName"
              render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
                <FormRow label="First Name" required error={error?.message}>
                  <TextInput
                    ref={registerRef('insuredFirstName')}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="Jane"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    autoCapitalize="words"
                    returnKeyType="next"
                    onSubmitEditing={() => focusField('insuredLastName')}
                  />
                </FormRow>
              )}
            />
            <Controller
              control={control}
              name="insuredLastName"
              render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
                <FormRow label="Last Name" required error={error?.message}>
                  <TextInput
                    ref={registerRef('insuredLastName')}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="Smith"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    autoCapitalize="words"
                    returnKeyType="next"
                    onSubmitEditing={() => focusField('insuredPhone')}
                  />
                </FormRow>
              )}
            />
            <Controller
              control={control}
              name="insuredPhone"
              render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
                <FormRow label="Phone" error={error?.message}>
                  <TextInput
                    ref={registerRef('insuredPhone')}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="(555) 000-0000"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    keyboardType="phone-pad"
                    returnKeyType="next"
                    onSubmitEditing={() => focusField('propertyAddress')}
                  />
                </FormRow>
              )}
            />
            <Controller
              control={control}
              name="propertyAddress"
              render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
                <FormRow label="Address" required error={error?.message}>
                  <TextInput
                    ref={registerRef('propertyAddress')}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="123 Main St, City, ST"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    returnKeyType="next"
                    onSubmitEditing={() => focusField('insuranceCompany')}
                  />
                </FormRow>
              )}
            />
            <Controller
              control={control}
              name="dateOfLoss"
              render={({ field: { value, onChange }, fieldState: { error } }) => (
                <>
                  <FormRow label="Date of Loss" last error={error?.message}>
                    <Pressable onPress={() => setShowDatePicker(true)} hitSlop={8}>
                      <Text className={`text-body ${value ? 'text-foreground' : 'text-hint'}`}>
                        {value ? formatDisplayDate(value) : 'Select a date'}
                      </Text>
                    </Pressable>
                  </FormRow>
                  {showDatePicker && (
                    <DateTimePicker
                      mode="date"
                      display="spinner"
                      value={parsePickerDate(value)}
                      onChange={(_event: DateTimePickerEvent, selectedDate?: Date) => {
                        setShowDatePicker(false);
                        if (selectedDate) {
                          onChange(selectedDate.toLocaleDateString('en-CA')); // yields YYYY-MM-DD
                        }
                      }}
                    />
                  )}
                </>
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
              render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
                <FormRow label="Company" error={error?.message}>
                  <TextInput
                    ref={registerRef('insuranceCompany')}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="Insurance Co."
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    returnKeyType="next"
                    onSubmitEditing={() => focusField('claimNumber')}
                  />
                </FormRow>
              )}
            />
            <Controller
              control={control}
              name="claimNumber"
              render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
                <FormRow label="Claim #" required error={error?.message}>
                  <TextInput
                    ref={registerRef('claimNumber')}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="CL-2025-XXXXX"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    autoCapitalize="characters"
                    returnKeyType="next"
                    onSubmitEditing={() => focusField('adjusterName')}
                  />
                </FormRow>
              )}
            />
            <Controller
              control={control}
              name="adjusterName"
              render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
                <FormRow label="Adjuster" error={error?.message}>
                  <TextInput
                    ref={registerRef('adjusterName')}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="Last, First"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    autoCapitalize="words"
                    returnKeyType="next"
                    onSubmitEditing={() => focusField('adjusterPhone')}
                  />
                </FormRow>
              )}
            />
            <Controller
              control={control}
              name="adjusterPhone"
              render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
                <FormRow label="Adj. Phone" last error={error?.message}>
                  <TextInput
                    ref={registerRef('adjusterPhone')}
                    value={value}
                    onChangeText={onChange}
                    onBlur={onBlur}
                    placeholder="(555) 000-0000"
                    placeholderTextColor={t.foregroundHint}
                    style={inputStyle}
                    keyboardType="phone-pad"
                    returnKeyType="done"
                    onSubmitEditing={() => handleSubmit(onSubmit)()}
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
