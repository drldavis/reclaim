import { Control, Controller } from "react-hook-form";
import { View } from "react-native";
import { DateInput, Input, Text } from "./ui";
import { useFieldFocus } from "../lib/useFieldFocus";
import { JobFormValues } from "../lib/jobFormSchema";

function SectionHeader({ children }: { children: string }) {
  return (
    <Text className="text-micro font-semibold text-hint uppercase tracking-widest mt-6 mb-2">
      {children}
    </Text>
  );
}

export function JobForm({
  control,
  onSubmit,
}: {
  control: Control<JobFormValues>;
  onSubmit: () => void;
}) {
  const { registerRef, focusField } = useFieldFocus<keyof JobFormValues>();

  return (
    <>
      <SectionHeader>Insured</SectionHeader>
      <View className="gap-3">
        <Controller
          control={control}
          name="insuredFirstName"
          render={({
            field: { onChange, onBlur, value },
            fieldState: { error },
          }) => (
            <Input
              ref={registerRef("insuredFirstName")}
              label="First Name"
              required
              onChangeText={onChange}
              onBlur={onBlur}
              value={value}
              error={error?.message}
              returnKeyType="next"
              onSubmitEditing={() => focusField("insuredLastName")}
            />
          )}
        />
        <Controller
          control={control}
          name="insuredLastName"
          render={({
            field: { onChange, onBlur, value },
            fieldState: { error },
          }) => (
            <Input
              ref={registerRef("insuredLastName")}
              label="Last Name"
              required
              onChangeText={onChange}
              onBlur={onBlur}
              value={value}
              error={error?.message}
              returnKeyType="next"
              onSubmitEditing={() => focusField("insuredPhone")}
            />
          )}
        />
        <Controller
          control={control}
          name="insuredPhone"
          render={({
            field: { onChange, onBlur, value },
            fieldState: { error },
          }) => (
            <Input
              ref={registerRef("insuredPhone")}
              label="Phone"
              keyboardType="phone-pad"
              onChangeText={onChange}
              onBlur={onBlur}
              value={value}
              error={error?.message}
              returnKeyType="next"
              onSubmitEditing={() => focusField("insuredEmail")}
            />
          )}
        />
        <Controller
          control={control}
          name="insuredEmail"
          render={({
            field: { onChange, onBlur, value },
            fieldState: { error },
          }) => (
            <Input
              ref={registerRef("insuredEmail")}
              label="Email"
              keyboardType="email-address"
              autoCapitalize="none"
              onChangeText={onChange}
              onBlur={onBlur}
              value={value}
              error={error?.message}
              returnKeyType="next"
              onSubmitEditing={() => focusField("propertyAddress")}
            />
          )}
        />
        <Controller
          control={control}
          name="propertyAddress"
          render={({
            field: { onChange, onBlur, value },
            fieldState: { error },
          }) => (
            <Input
              ref={registerRef("propertyAddress")}
              label="Property Address"
              required
              onChangeText={onChange}
              onBlur={onBlur}
              value={value}
              error={error?.message}
              returnKeyType="next"
              onSubmitEditing={() => focusField("insuranceCompany")}
            />
          )}
        />
      </View>

      <SectionHeader>Dates</SectionHeader>
      <View className="gap-3">
        <Controller
          control={control}
          name="dateOfLoss"
          render={({
            field: { onChange, onBlur, value },
            fieldState: { error },
          }) => (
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
          render={({
            field: { onChange, onBlur, value },
            fieldState: { error },
          }) => (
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

      <SectionHeader>Insurance</SectionHeader>
      <View className="gap-3">
        <Controller
          control={control}
          name="insuranceCompany"
          render={({
            field: { onChange, onBlur, value },
            fieldState: { error },
          }) => (
            <Input
              ref={registerRef("insuranceCompany")}
              label="Insurance Company"
              onChangeText={onChange}
              onBlur={onBlur}
              value={value}
              error={error?.message}
              returnKeyType="next"
              onSubmitEditing={() => focusField("policyNumber")}
            />
          )}
        />
        <Controller
          control={control}
          name="policyNumber"
          render={({
            field: { onChange, onBlur, value },
            fieldState: { error },
          }) => (
            <Input
              ref={registerRef("policyNumber")}
              label="Policy Number"
              onChangeText={onChange}
              onBlur={onBlur}
              value={value}
              error={error?.message}
              returnKeyType="next"
              onSubmitEditing={() => focusField("claimNumber")}
            />
          )}
        />
        <Controller
          control={control}
          name="claimNumber"
          render={({
            field: { onChange, onBlur, value },
            fieldState: { error },
          }) => (
            <Input
              ref={registerRef("claimNumber")}
              label="Claim Number"
              onChangeText={onChange}
              onBlur={onBlur}
              value={value}
              error={error?.message}
              returnKeyType="next"
              onSubmitEditing={() => focusField("adjusterName")}
            />
          )}
        />
      </View>

      <SectionHeader>Adjuster</SectionHeader>
      <View className="gap-3">
        <Controller
          control={control}
          name="adjusterName"
          render={({
            field: { onChange, onBlur, value },
            fieldState: { error },
          }) => (
            <Input
              ref={registerRef("adjusterName")}
              label="Adjuster Name"
              onChangeText={onChange}
              onBlur={onBlur}
              value={value}
              error={error?.message}
              returnKeyType="next"
              onSubmitEditing={() => focusField("adjusterPhone")}
            />
          )}
        />
        <Controller
          control={control}
          name="adjusterPhone"
          render={({
            field: { onChange, onBlur, value },
            fieldState: { error },
          }) => (
            <Input
              ref={registerRef("adjusterPhone")}
              label="Adjuster Phone"
              keyboardType="phone-pad"
              onChangeText={onChange}
              onBlur={onBlur}
              value={value}
              error={error?.message}
              returnKeyType="done"
              onSubmitEditing={onSubmit}
            />
          )}
        />
      </View>
    </>
  );
}
