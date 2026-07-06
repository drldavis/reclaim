import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { useEffect, useRef } from 'react';
import { Controller, useForm } from 'react-hook-form';
import { Alert, ActivityIndicator, KeyboardAvoidingView, Platform, Pressable, ScrollView, TextInput, View } from 'react-native';
import { useQueryClient } from '@tanstack/react-query';
import { useApiClient } from '../../../../lib/api';
import { logger } from '../../../../lib/logger';
import { useJobDetail } from '../../../../lib/hooks/useJobDetail';
import { BackButton, DateInput, Input, Text } from '../../../../components/ui';

const headerActionStyle = {
  alignItems: 'center' as const,
  justifyContent: 'center' as const,
  minWidth: 80,
  paddingHorizontal: 8,
};

type EditJobFormValues = {
  insuredFirstName: string;
  insuredLastName: string;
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

export default function EditJobScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const { job, isLoading } = useJobDetail(id);
  const api = useApiClient();
  const queryClient = useQueryClient();
  const router = useRouter();
  const inputRefs = useRef<Partial<Record<keyof EditJobFormValues, TextInput | null>>>({});

  const {
    control,
    handleSubmit,
    reset,
    trigger,
    formState: { isSubmitting },
  } = useForm<EditJobFormValues>({
    mode: 'onChange',
    defaultValues: {
      insuredFirstName: '',
      insuredLastName: '',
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

  const focusField = (name: keyof EditJobFormValues) => {
    inputRefs.current[name]?.focus();
  };

  const onSubmit = async (values: EditJobFormValues) => {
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
        <ScrollView contentContainerClassName="px-4 pb-4">
          {/* Insured */}
          <Text className="text-micro font-semibold text-hint uppercase tracking-widest mt-6 mb-2">
            Insured
          </Text>
          <View className="gap-3">
            <Controller
              control={control}
              name="insuredFirstName"
              render={({ field: { onChange, onBlur, value }, fieldState: { error } }) => (
                <Input
                  ref={(ref) => { inputRefs.current.insuredFirstName = ref; }}
                  label="First Name"
                  onChangeText={onChange}
                  onBlur={onBlur}
                  value={value}
                  error={error?.message}
                  returnKeyType="next"
                  onSubmitEditing={() => focusField('insuredLastName')}
                />
              )}
            />
            <Controller
              control={control}
              name="insuredLastName"
              render={({ field: { onChange, onBlur, value }, fieldState: { error } }) => (
                <Input
                  ref={(ref) => { inputRefs.current.insuredLastName = ref; }}
                  label="Last Name"
                  onChangeText={onChange}
                  onBlur={onBlur}
                  value={value}
                  error={error?.message}
                  returnKeyType="next"
                  onSubmitEditing={() => focusField('insuredPhone')}
                />
              )}
            />
            <Controller
              control={control}
              name="insuredPhone"
              render={({ field: { onChange, onBlur, value }, fieldState: { error } }) => (
                <Input
                  ref={(ref) => { inputRefs.current.insuredPhone = ref; }}
                  label="Phone"
                  keyboardType="phone-pad"
                  onChangeText={onChange}
                  onBlur={onBlur}
                  value={value}
                  error={error?.message}
                  returnKeyType="next"
                  onSubmitEditing={() => focusField('insuredEmail')}
                />
              )}
            />
            <Controller
              control={control}
              name="insuredEmail"
              render={({ field: { onChange, onBlur, value }, fieldState: { error } }) => (
                <Input
                  ref={(ref) => { inputRefs.current.insuredEmail = ref; }}
                  label="Email"
                  keyboardType="email-address"
                  autoCapitalize="none"
                  onChangeText={onChange}
                  onBlur={onBlur}
                  value={value}
                  error={error?.message}
                  returnKeyType="next"
                  onSubmitEditing={() => focusField('propertyAddress')}
                />
              )}
            />
            <Controller
              control={control}
              name="propertyAddress"
              render={({ field: { onChange, onBlur, value }, fieldState: { error } }) => (
                <Input
                  ref={(ref) => { inputRefs.current.propertyAddress = ref; }}
                  label="Property Address"
                  onChangeText={onChange}
                  onBlur={onBlur}
                  value={value}
                  error={error?.message}
                  returnKeyType="next"
                  onSubmitEditing={() => focusField('insuranceCompany')}
                />
              )}
            />
          </View>

          {/* Dates */}
          <Text className="text-micro font-semibold text-hint uppercase tracking-widest mt-6 mb-2">
            Dates
          </Text>
          <View className="gap-3">
            <Controller
              control={control}
              name="dateOfLoss"
              render={({ field: { onChange, onBlur, value }, fieldState: { error } }) => (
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
              render={({ field: { onChange, onBlur, value }, fieldState: { error } }) => (
                <DateInput
                  label="Date Started"
                  value={value}
                  onChange={onChange}
                  onBlur={onBlur}
                  error={error?.message}
                />
              )}
            />
          </View>

          {/* Insurance */}
          <Text className="text-micro font-semibold text-hint uppercase tracking-widest mt-6 mb-2">
            Insurance
          </Text>
          <View className="gap-3">
            <Controller
              control={control}
              name="insuranceCompany"
              render={({ field: { onChange, onBlur, value }, fieldState: { error } }) => (
                <Input
                  ref={(ref) => { inputRefs.current.insuranceCompany = ref; }}
                  label="Insurance Company"
                  onChangeText={onChange}
                  onBlur={onBlur}
                  value={value}
                  error={error?.message}
                  returnKeyType="next"
                  onSubmitEditing={() => focusField('policyNumber')}
                />
              )}
            />
            <Controller
              control={control}
              name="policyNumber"
              render={({ field: { onChange, onBlur, value }, fieldState: { error } }) => (
                <Input
                  ref={(ref) => { inputRefs.current.policyNumber = ref; }}
                  label="Policy Number"
                  onChangeText={onChange}
                  onBlur={onBlur}
                  value={value}
                  error={error?.message}
                  returnKeyType="next"
                  onSubmitEditing={() => focusField('claimNumber')}
                />
              )}
            />
            <Controller
              control={control}
              name="claimNumber"
              render={({ field: { onChange, onBlur, value }, fieldState: { error } }) => (
                <Input
                  ref={(ref) => { inputRefs.current.claimNumber = ref; }}
                  label="Claim Number"
                  onChangeText={onChange}
                  onBlur={onBlur}
                  value={value}
                  error={error?.message}
                  returnKeyType="next"
                  onSubmitEditing={() => focusField('adjusterName')}
                />
              )}
            />
          </View>

          {/* Adjuster */}
          <Text className="text-micro font-semibold text-hint uppercase tracking-widest mt-6 mb-2">
            Adjuster
          </Text>
          <View className="gap-3">
            <Controller
              control={control}
              name="adjusterName"
              render={({ field: { onChange, onBlur, value }, fieldState: { error } }) => (
                <Input
                  ref={(ref) => { inputRefs.current.adjusterName = ref; }}
                  label="Adjuster Name"
                  onChangeText={onChange}
                  onBlur={onBlur}
                  value={value}
                  error={error?.message}
                  returnKeyType="next"
                  onSubmitEditing={() => focusField('adjusterPhone')}
                />
              )}
            />
            <Controller
              control={control}
              name="adjusterPhone"
              render={({ field: { onChange, onBlur, value }, fieldState: { error } }) => (
                <Input
                  ref={(ref) => { inputRefs.current.adjusterPhone = ref; }}
                  label="Adjuster Phone"
                  keyboardType="phone-pad"
                  onChangeText={onChange}
                  onBlur={onBlur}
                  value={value}
                  error={error?.message}
                  returnKeyType="done"
                  onSubmitEditing={() => handleSubmit(onSubmit)()}
                />
              )}
            />
          </View>

        </ScrollView>
      </KeyboardAvoidingView>
    </>
  );
}
