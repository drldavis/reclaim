import { z } from 'zod';

const optionalPhone = z
  .string()
  .regex(/^[\d\s()+.-]*$/, 'Invalid phone number');

// Shared by the new-job and edit-job screens. Dates are YYYY-MM-DD strings
// set by the DateInput picker, so they need no format rule here.
export const jobFormSchema = z.object({
  insuredFirstName: z.string().trim().min(1, 'First name is required'),
  insuredLastName: z.string().trim().min(1, 'Last name is required'),
  insuredPhone: optionalPhone,
  insuredEmail: z.email('Invalid email address').or(z.literal('')),
  propertyAddress: z.string().trim().min(1, 'Property address is required'),
  dateOfLoss: z.string(),
  dateStarted: z.string(),
  insuranceCompany: z.string(),
  policyNumber: z.string(),
  claimNumber: z.string().trim().min(1, 'Claim number is required'),
  adjusterName: z.string(),
  adjusterPhone: optionalPhone,
});

export type JobFormValues = z.infer<typeof jobFormSchema>;

export const emptyJobFormValues: JobFormValues = {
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
};
