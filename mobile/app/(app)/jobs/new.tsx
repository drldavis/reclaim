import { useRouter } from 'expo-router';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useCreateJob } from '../../../lib/hooks/useCreateJob';
import { JobFormScreen } from '../../../components/JobFormScreen';
import {
  emptyJobFormValues,
  jobFormSchema,
  JobFormValues,
} from '../../../lib/jobFormSchema';

export default function NewJobScreen() {
  const router = useRouter();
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
    <JobFormScreen
      title="New Job"
      backFallbackHref="/"
      backLabel="Jobs"
      submitLabel="Create"
      submittingLabel="Creating…"
      control={control}
      onSubmit={handleSubmit(onSubmit)}
      isSubmitting={isSubmitting}
    />
  );
}
