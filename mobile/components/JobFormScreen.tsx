import { Stack } from 'expo-router';
import { Control } from 'react-hook-form';
import { KeyboardAvoidingView, Platform, Pressable, ScrollView } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { useHeaderHeight } from '@react-navigation/elements';
import { BackButton, Text } from './ui';
import { JobForm } from './JobForm';
import { JobFormValues } from '../lib/jobFormSchema';

const headerActionStyle = {
  alignItems: 'center' as const,
  justifyContent: 'center' as const,
  minWidth: 80,
  paddingHorizontal: 8,
};

type JobFormScreenProps = {
  title: string;
  fallbackBackButton?: {
    fallbackTo: string;
    label: string;
  };
  submitLabel: string;
  submittingLabel: string;
  control: Control<JobFormValues>;
  onSubmit: () => void;
  isSubmitting: boolean;
  isSubmitDisabled?: boolean;
};

/**
 * Screen shell shared by the create- and edit-job routes: header with a back
 * button and a submit action, wrapping the job form in a keyboard-aware scroll
 * view. Routes can provide a fallback back button when they must support
 * navigation without stack history; otherwise the native stack renders it.
 */
export function JobFormScreen({
  title,
  fallbackBackButton,
  submitLabel,
  submittingLabel,
  control,
  onSubmit,
  isSubmitting,
  isSubmitDisabled = false,
}: JobFormScreenProps) {
  const { bottom } = useSafeAreaInsets();
  const headerHeight = useHeaderHeight();

  return (
    <>
      <Stack.Screen
        options={{
          title,
          headerLeft: fallbackBackButton
            ? () => (
                <BackButton
                  to={fallbackBackButton.fallbackTo}
                  label={fallbackBackButton.label}
                />
              )
            : undefined,
          headerRight: () => (
            <Pressable
              onPress={onSubmit}
              disabled={isSubmitting || isSubmitDisabled}
              style={headerActionStyle}
            >
              <Text
                className={`${isSubmitDisabled ? 'text-hint' : 'text-primary'} font-semibold text-body text-center`}
              >
                {isSubmitting ? submittingLabel : submitLabel}
              </Text>
            </Pressable>
          ),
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
        </ScrollView>
      </KeyboardAvoidingView>
    </>
  );
}
