import { useNavigation, usePreventRemove } from '@react-navigation/native';
import { useHeaderHeight } from '@react-navigation/elements';
import { Stack } from 'expo-router';
import { useCallback, useEffect, useLayoutEffect, useMemo, useState } from 'react';
import { Alert, KeyboardAvoidingView, Platform, ScrollView, View } from 'react-native';
import { Controller, type FieldPath, useForm, useFormState, useWatch } from 'react-hook-form';
import { ApiError } from '../lib/api';
import { resolveCalendarDay, resolveDeviceTimeZone } from '../lib/dates';
import {
  HUMIDITY_READING_LOCATIONS,
  buildHumidityReadingRequest,
  createEmptyHumidityReadingDraft,
  humidityReadingToDraft,
  type HumidityReading,
  type HumidityReadingDraft,
} from '../lib/humidityReadings';
import { useCreateHumidityReading } from '../lib/hooks/useCreateHumidityReading';
import { useDeleteHumidityReading } from '../lib/hooks/useDeleteHumidityReading';
import { useHumidityReadings } from '../lib/hooks/useHumidityReadings';
import { useUpdateHumidityReading } from '../lib/hooks/useUpdateHumidityReading';
import {
  BackButton,
  Button,
  DateInput,
  Text,
  formatDisplayDate,
  useHeaderTextActionOptions,
} from './ui';
import { HumidityReadingGroup } from './HumidityReadingGroup';

type HumidityReadingFormProps = {
  jobId: string;
  reading?: HumidityReading;
  onSaved: () => void;
};

export function HumidityReadingForm({ jobId, reading, onSaved }: HumidityReadingFormProps) {
  const navigation = useNavigation();
  const headerHeight = useHeaderHeight();
  const isEdit = reading !== undefined;
  const readingsQuery = useHumidityReadings(jobId);
  const createReading = useCreateHumidityReading(jobId);
  const updateReading = useUpdateHumidityReading(jobId);
  const deleteReading = useDeleteHumidityReading(jobId);
  const [formError, setFormError] = useState<string | null>(null);
  const [isDeleting, setIsDeleting] = useState(false);

  const occupiedDates = useMemo(
    () =>
      (readingsQuery.data?.entries ?? [])
        .filter((item) => !isEdit || item.id !== reading.id)
        .map((item) => ({ readingId: item.id, loggedDate: item.logged_date })),
    [isEdit, reading?.id, readingsQuery.data?.entries],
  );

  const {
    control,
    handleSubmit,
    setError,
    clearErrors,
    reset,
    getValues,
    formState: { isDirty },
  } = useForm<HumidityReadingDraft>({
    defaultValues: isEdit
      ? humidityReadingToDraft(reading)
      : createEmptyHumidityReadingDraft(
          resolveCalendarDay(new Date(), resolveDeviceTimeZone()),
        ),
  });
  const { isSubmitting } = useFormState({ control });
  const isBusy = isSubmitting || isDeleting;
  const loggedDate = useWatch({ control, name: 'loggedDate' });

  useEffect(() => {
    const result = buildHumidityReadingRequest(getValues(), {
      now: new Date(),
      timeZone: resolveDeviceTimeZone(),
      occupiedDates,
      currentReadingId: reading?.id,
    });
    const dateError = result.success ? undefined : result.errors.loggedDate;
    if (dateError) {
      setError('loggedDate', { type: 'validate', message: dateError });
    } else {
      clearErrors('loggedDate');
    }
  }, [clearErrors, getValues, loggedDate, occupiedDates, reading?.id, setError]);

  const onSubmit = useCallback(
    async (draft: HumidityReadingDraft) => {
      setFormError(null);
      clearErrors();
      const result = buildHumidityReadingRequest(draft, {
        now: new Date(),
        timeZone: resolveDeviceTimeZone(),
        occupiedDates,
        currentReadingId: reading?.id,
      });

      if (!result.success) {
        for (const [field, message] of Object.entries(result.errors)) {
          setError(field as FieldPath<HumidityReadingDraft>, {
            type: 'validate',
            message,
          });
        }
        return;
      }

      try {
        const savedReading = isEdit
          ? await updateReading.mutateAsync({ readingId: reading.id, request: result.request })
          : await createReading.mutateAsync(result.request);
        reset(humidityReadingToDraft(savedReading));
        onSaved();
      } catch (error) {
        if (error instanceof ApiError && error.status === 409) {
          setError('loggedDate', {
            type: 'server',
            message: error.detail ?? 'A reading already exists for this date.',
          });
        } else {
          setFormError('The reading could not be saved. Please try again.');
        }
      }
    },
    [clearErrors, createReading, isEdit, occupiedDates, onSaved, reading?.id, reset, setError, updateReading],
  );

  const submitForm = useCallback(() => {
    void handleSubmit(onSubmit)();
  }, [handleSubmit, onSubmit]);

  const saveActionOptions = useHeaderTextActionOptions({
    label: isSubmitting ? 'Saving…' : 'Save',
    accessibilityLabel: 'Save Reading',
    onPress: submitForm,
    disabled: isBusy,
  });

  useLayoutEffect(() => {
    navigation.setOptions({
      title: isEdit ? 'Edit Reading' : 'New Reading',
      headerLeft: () => (
        <BackButton fallbackHref={`/jobs/${jobId}/humidity-readings`} label="Back" />
      ),
      ...saveActionOptions,
    });
  }, [isEdit, jobId, navigation, saveActionOptions]);

  usePreventRemove(isDirty, ({ data }) => {
    Alert.alert('Discard changes?', undefined, [
      { text: 'Keep Editing', style: 'cancel' },
      {
        text: 'Discard Changes',
        style: 'destructive',
        onPress: () => navigation.dispatch(data.action),
      },
    ]);
  });

  const confirmDelete = useCallback(() => {
    if (!isEdit) return;
    const dateLabel = formatDisplayDate(reading.logged_date);

    Alert.alert(`Delete ${dateLabel} reading?`, undefined, [
      { text: 'Cancel', style: 'cancel' },
      {
        text: 'Delete',
        style: 'destructive',
        onPress: async () => {
          setIsDeleting(true);
          setFormError(null);
          try {
            await deleteReading.mutateAsync(reading.id);
            onSaved();
          } catch {
            setFormError('The reading could not be deleted. Please try again.');
          } finally {
            setIsDeleting(false);
          }
        },
      },
    ]);
  }, [deleteReading, isEdit, onSaved, reading]);

  return (
    <>
      <Stack.Screen
        options={{
          gestureEnabled: !isBusy,
        }}
      />
      <KeyboardAvoidingView
        className="flex-1 bg-background"
        behavior={Platform.OS === 'ios' ? 'padding' : undefined}
        keyboardVerticalOffset={headerHeight}
      >
        <ScrollView
          className="flex-1"
          contentContainerStyle={{ paddingHorizontal: 16, paddingBottom: 40 }}
          keyboardShouldPersistTaps="handled"
          keyboardDismissMode="on-drag"
        >
          <View className="pt-4">
            <Controller
              control={control}
              name="loggedDate"
              render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
                <DateInput
                  label="Reading date"
                  value={value}
                  onChange={(nextValue) => {
                    clearErrors('loggedDate');
                    setFormError(null);
                    onChange(nextValue);
                  }}
                  onBlur={onBlur}
                  error={error?.message}
                  disabled={isBusy}
                  maximumDate={new Date()}
                  clearable={false}
                />
              )}
            />
          </View>

          {HUMIDITY_READING_LOCATIONS.map(({ key }) => (
            <HumidityReadingGroup
              key={key}
              location={key}
              control={control}
              clearErrors={clearErrors}
              disabled={isBusy}
            />
          ))}

          {formError ? (
            <Text accessibilityRole="alert" className="text-caption text-destructive mt-4">
              {formError}
            </Text>
          ) : null}

          {isEdit ? (
            <View className="mt-8">
              <Button
                variant="destructive"
                onPress={confirmDelete}
                disabled={isBusy}
                accessibilityLabel="Delete Reading"
              >
                Delete Reading
              </Button>
            </View>
          ) : null}
        </ScrollView>
      </KeyboardAvoidingView>
    </>
  );
}
