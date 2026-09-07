import { Stack } from 'expo-router';
import { Control } from 'react-hook-form';
import { KeyboardAvoidingView, Platform, ScrollView } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { useHeaderHeight } from '@react-navigation/elements';
import { BackButton, useHeaderTextActionOptions } from './ui';
import { JobForm } from './JobForm';
import { JobFormValues } from '../lib/jobFormSchema';
import type { ReactNode } from 'react';

type JobFormScreenProps = {
  title: string;
  backFallbackHref: string;
  backLabel: string;
  submitLabel: string;
  submittingLabel: string;
  control: Control<JobFormValues>;
  onSubmit: () => void;
  isSubmitting: boolean;
  isSubmitDisabled?: boolean;
  footer?: ReactNode;
};

/**
 * Screen shell shared by the create- and edit-job routes: header with a back
 * button and a submit action, wrapping the job form in a keyboard-aware scroll
 * view. The back button returns through stack history when available and uses
 * the supplied fallback for direct links.
 */
export function JobFormScreen({
  title,
  backFallbackHref,
  backLabel,
  submitLabel,
  submittingLabel,
  control,
  onSubmit,
  isSubmitting,
  isSubmitDisabled = false,
  footer,
}: JobFormScreenProps) {
  const { bottom } = useSafeAreaInsets();
  const headerHeight = useHeaderHeight();
  const submitActionOptions = useHeaderTextActionOptions({
    label: isSubmitting ? submittingLabel : submitLabel,
    accessibilityLabel: submitLabel,
    onPress: onSubmit,
    disabled: isSubmitting || isSubmitDisabled,
  });

  return (
    <>
      <Stack.Screen
        options={{
          title,
          headerLeft: () => (
            <BackButton fallbackHref={backFallbackHref} label={backLabel} />
          ),
          ...submitActionOptions,
        }}
      />
      <KeyboardAvoidingView
        className="flex-1 bg-background"
        behavior={Platform.OS === 'ios' ? 'padding' : undefined}
        // KeyboardAvoidingView measures its frame relative to its parent, but
        // compares it against the keyboard's absolute screen position — so the
        // padding comes up short by the height of the stack header above it.
        keyboardVerticalOffset={headerHeight}
      >
        <ScrollView
          contentContainerClassName="px-4"
          contentContainerStyle={{ paddingBottom: bottom + 16 }}
          keyboardShouldPersistTaps="handled"
        >
          <JobForm control={control} onSubmit={onSubmit} />
          {footer}
        </ScrollView>
      </KeyboardAvoidingView>
    </>
  );
}
