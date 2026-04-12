# Plan: Task 13 — Edit Job Screen

## Context
Task 9 scaffolded `app/(app)/jobs/[id]/edit.tsx` as a placeholder. This task implements the Edit Job screen. The user navigates here from the Job Detail screen's "Edit job details" link. The form pre-fills with the job's current field values, the user edits what they want, and tapping Save calls `PATCH /jobs/:id` with the updated fields.

The form shape is identical to the Create Job form (task 11), so the same `Field` helper pattern is reused. The key difference is pre-filled initial values and a PATCH mutation instead of POST.

---

## Step 1 — Edit Job Screen (`app/(app)/jobs/[id]/edit.tsx`)

```tsx
import { useLocalSearchParams, useRouter } from 'expo-router';
import { useEffect } from 'react';
import { Controller, useForm } from 'react-hook-form';
import {
  ActivityIndicator,
  Alert,
  KeyboardAvoidingView,
  Platform,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  TouchableOpacity,
  View,
} from 'react-native';
import { useQueryClient } from '@tanstack/react-query';
import { useApiClient } from '../../../../lib/api';
import { useJobDetail } from '../../../../lib/hooks/useJobDetail';

type EditJobFormValues = {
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

export default function EditJobScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const router = useRouter();
  const api = useApiClient();
  const queryClient = useQueryClient();
  const { job, isLoading } = useJobDetail(id);

  const {
    control,
    handleSubmit,
    reset,
    formState: { isSubmitting },
  } = useForm<EditJobFormValues>({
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

  // Pre-fill form once job data loads. `reset` replaces all field values at once.
  useEffect(() => {
    if (job) {
      reset({
        insuredName: job.insured_name ?? '',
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
    }
  }, [job, reset]);

  async function onSubmit(values: EditJobFormValues) {
    try {
      await api.patch(`/jobs/${id}`, {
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

      // Invalidate the job detail cache so the Job Detail screen reflects the changes.
      await queryClient.invalidateQueries({ queryKey: ['jobs', id] });
      router.back();
    } catch (err: any) {
      Alert.alert('Failed to save', err.message ?? 'Unknown error');
    }
  }

  if (isLoading) {
    return (
      <View style={styles.center}>
        <ActivityIndicator size="large" />
      </View>
    );
  }

  return (
    <KeyboardAvoidingView
      style={styles.flex}
      behavior={Platform.OS === 'ios' ? 'padding' : undefined}
    >
      <ScrollView
        style={styles.flex}
        contentContainerStyle={styles.content}
        keyboardShouldPersistTaps="handled"
      >
        <Text style={styles.sectionHeader}>Insured</Text>
        <Field label="Name" name="insuredName" control={control} />
        <Field label="Phone" name="insuredPhone" control={control} keyboardType="phone-pad" />
        <Field label="Email" name="insuredEmail" control={control} keyboardType="email-address" />
        <Field label="Property Address" name="propertyAddress" control={control} />

        <Text style={styles.sectionHeader}>Dates</Text>
        <Field label="Date of Loss (YYYY-MM-DD)" name="dateOfLoss" control={control} placeholder="2024-01-15" />
        <Field label="Date Started (YYYY-MM-DD)" name="dateStarted" control={control} placeholder="2024-01-16" />

        <Text style={styles.sectionHeader}>Insurance</Text>
        <Field label="Insurance Company" name="insuranceCompany" control={control} />
        <Field label="Policy Number" name="policyNumber" control={control} />
        <Field label="Claim Number" name="claimNumber" control={control} />

        <Text style={styles.sectionHeader}>Adjuster</Text>
        <Field label="Adjuster Name" name="adjusterName" control={control} />
        <Field label="Adjuster Phone" name="adjusterPhone" control={control} keyboardType="phone-pad" />

        <TouchableOpacity
          style={[styles.button, isSubmitting && styles.buttonDisabled]}
          onPress={handleSubmit(onSubmit)}
          disabled={isSubmitting}
        >
          {isSubmitting ? (
            <ActivityIndicator color="#fff" />
          ) : (
            <Text style={styles.buttonText}>Save</Text>
          )}
        </TouchableOpacity>

        <TouchableOpacity style={styles.cancelButton} onPress={() => router.back()}>
          <Text style={styles.cancelText}>Cancel</Text>
        </TouchableOpacity>
      </ScrollView>
    </KeyboardAvoidingView>
  );
}

function Field({
  label,
  name,
  control,
  keyboardType,
  placeholder,
}: {
  label: string;
  name: keyof EditJobFormValues;
  control: any;
  keyboardType?: 'default' | 'phone-pad' | 'email-address';
  placeholder?: string;
}) {
  return (
    <View style={styles.fieldContainer}>
      <Text style={styles.label}>{label}</Text>
      <Controller
        control={control}
        name={name}
        render={({ field: { value, onChange, onBlur } }) => (
          <TextInput
            style={styles.input}
            value={value}
            onChangeText={onChange}
            onBlur={onBlur}
            placeholder={placeholder ?? ''}
            placeholderTextColor="#bbb"
            autoCapitalize="none"
            keyboardType={keyboardType ?? 'default'}
          />
        )}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1, backgroundColor: '#fff' },
  center: { flex: 1, alignItems: 'center', justifyContent: 'center' },
  content: { padding: 16, paddingBottom: 48 },
  sectionHeader: {
    fontSize: 13,
    fontWeight: '600',
    color: '#888',
    textTransform: 'uppercase',
    letterSpacing: 0.5,
    marginTop: 24,
    marginBottom: 8,
  },
  fieldContainer: { marginBottom: 12 },
  label: { fontSize: 13, color: '#444', marginBottom: 4 },
  input: {
    borderWidth: 1,
    borderColor: '#ddd',
    borderRadius: 8,
    padding: 12,
    fontSize: 16,
    color: '#111',
    backgroundColor: '#fafafa',
  },
  button: {
    marginTop: 32,
    backgroundColor: '#2563EB',
    borderRadius: 10,
    padding: 16,
    alignItems: 'center',
  },
  buttonDisabled: { backgroundColor: '#93c5fd' },
  buttonText: { color: '#fff', fontSize: 16, fontWeight: '600' },
  cancelButton: { marginTop: 12, alignItems: 'center', padding: 12 },
  cancelText: { color: '#888', fontSize: 16 },
});
```

---

## Step 2 — Expand `useJobDetail` Return Type

The `useJobDetail` hook introduced in task 12 returns a `Job` type with a subset of fields. The Edit screen needs additional fields to pre-fill the form. Update `mobile/lib/hooks/useJobDetail.ts` to include all job fields:

```ts
type Job = {
  id: string;
  insured_name: string | null;
  insured_phone: string | null;
  insured_email: string | null;
  property_address: string | null;
  date_of_loss: string | null;
  date_started: string | null;
  insurance_company: string | null;
  policy_number: string | null;
  claim_number: string | null;
  adjuster_name: string | null;
  adjuster_phone: string | null;
  status: 'active' | 'completed' | 'archived';
  rooms: { id: string; name: string }[];
};
```

The Go API already returns all fields on `GET /jobs/:id` — this is purely a TypeScript type update.

---

## Notes

- **`reset` in `useEffect`:** React Hook Form's `reset` replaces all field values atomically. Calling it inside a `useEffect` that depends on `job` means it fires once when the data arrives. The `job` dependency means if the query refetches (e.g., after navigating back to this screen), the form reflects the latest values.
- **Cache invalidation:** After a successful save, `invalidateQueries(['jobs', id])` causes the Job Detail screen to re-fetch so it immediately reflects the updated values when the user navigates back.
- **PATCH body:** Empty strings are coerced to `null` to match the API's COALESCE pattern. A field set to `null` in the PATCH body leaves the DB value unchanged (COALESCE returns the existing value).

---

## Verification

- [ ] Screen renders without TypeScript errors
- [ ] Form pre-fills with the job's existing field values when the screen loads
- [ ] Editing a field and tapping Save persists the change (verify on Job Detail screen or via API)
- [ ] Clearing a field (setting it to empty string) and saving sends `null` — existing value is preserved via COALESCE
- [ ] Job Detail screen header reflects updated values after returning from Edit
- [ ] Loading spinner shown while job data is being fetched on first open
- [ ] API error on save shows an Alert
- [ ] Cancel navigates back without saving
