# Plan: Task 11 — Create Job Screen

## Context
Task 9 scaffolded `app/(app)/jobs/new.tsx` as a placeholder. This task implements the real Create Job form. The user fills in job details (insured info, property address, dates, insurance info, adjuster info), taps Create, and the app POSTs to `/jobs` then navigates to the new job's detail screen. All fields are optional at creation — the job can be filled in more completely later via the Edit Job screen (task 13).

State is entirely React Hook Form — no Zustand, no TanStack Query until after submission.

---

## Step 1 — Create Job Screen (`app/(app)/jobs/new.tsx`)

```tsx
import { useRouter } from 'expo-router';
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
import { useApiClient } from '../../../lib/api';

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

type CreatedJob = { id: string };

export default function NewJobScreen() {
  const router = useRouter();
  const api = useApiClient();

  const {
    control,
    handleSubmit,
    formState: { isSubmitting },
  } = useForm<NewJobFormValues>({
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

  async function onSubmit(values: NewJobFormValues) {
    try {
      const body = {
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
      };

      const job = await api.post<CreatedJob>('/jobs', body);
      router.replace(`/jobs/${job.id}`);
    } catch (err: any) {
      Alert.alert('Failed to create job', err.message ?? 'Unknown error');
    }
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
            <Text style={styles.buttonText}>Create Job</Text>
          )}
        </TouchableOpacity>

        <TouchableOpacity style={styles.cancelButton} onPress={() => router.back()}>
          <Text style={styles.cancelText}>Cancel</Text>
        </TouchableOpacity>
      </ScrollView>
    </KeyboardAvoidingView>
  );
}

// Inline field component — used only on this screen, not worth a separate file.
function Field({
  label,
  name,
  control,
  keyboardType,
  placeholder,
}: {
  label: string;
  name: keyof NewJobFormValues;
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

## Notes

- **Empty strings → null:** All optional fields are coerced to `null` before sending. The API treats `null` and missing fields identically (COALESCE pattern), but explicit `null` is cleaner.
- **Date format:** Date fields accept free-form text for MVP. The API stores them as `DATE` — invalid formats will produce a 400/500 from the API, caught by the `Alert`. Date pickers can replace these text inputs post-MVP.
- **No validation:** MVP skips client-side validation beyond what the API enforces. A required `insuredName` validator could be added by passing `rules={{ required: true }}` to `Controller`.
- **`router.replace`:** After creation the app replaces the nav stack entry so pressing Back from the Job Detail screen goes to the Jobs List, not back to the create form.

---

## Verification

- [ ] Screen renders without TypeScript errors
- [ ] All 11 fields accept input
- [ ] Tapping "Create Job" with all fields empty submits successfully and navigates to the new job's detail screen
- [ ] Tapping "Create Job" with fields filled in stores those values (verify by checking the Job Detail screen header or the API response)
- [ ] Back press from Job Detail goes to Jobs List (not back to Create Job)
- [ ] "Cancel" navigates back to the Jobs List without creating a job
- [ ] Loading state (spinner in button) shows during the API call
- [ ] API error (e.g., network down) shows an Alert with the error message
