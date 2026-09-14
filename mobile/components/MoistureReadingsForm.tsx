import { useNavigation, usePreventRemove } from '@react-navigation/native';
import { useHeaderHeight } from '@react-navigation/elements';
import { randomUUID } from 'expo-crypto';
import { Stack } from 'expo-router';
import { useCallback, useLayoutEffect, useMemo, useState } from 'react';
import { Alert, KeyboardAvoidingView, Platform, ScrollView, View } from 'react-native';
import {
  Controller,
  type FieldPath,
  useFieldArray,
  useForm,
  useFormState,
} from 'react-hook-form';
import { ApiError } from '../lib/api';
import { resolveCalendarDay, resolveDeviceTimeZone } from '../lib/dates';
import { useDeleteMoistureReadingDay } from '../lib/hooks/useDeleteMoistureReadingDay';
import { useSaveMoistureReadingDay } from '../lib/hooks/useSaveMoistureReadingDay';
import {
  buildMoistureReadingDayRequest,
  moistureReadingDayToDraft,
  seedMoistureReadingDraft,
  type MoistureReadingDraft,
  type MoistureReadingHistory,
} from '../lib/moistureReadings';
import { MoistureReadingFields } from './MoistureReadingFields';
import {
  BackButton,
  Button,
  DateInput,
  Text,
  useHeaderTextActionOptions,
} from './ui';

type MoistureReadingsFormProps = {
  jobId: string;
  roomId: string;
  history: MoistureReadingHistory;
  onSaved: () => void;
};

export function MoistureReadingsForm({
  jobId,
  roomId,
  history,
  onSaved,
}: MoistureReadingsFormProps) {
  const navigation = useNavigation();
  const headerHeight = useHeaderHeight();
  const timeZone = useMemo(resolveDeviceTimeZone, []);
  const today = useMemo(() => resolveCalendarDay(new Date(), timeZone), [timeZone]);
  const initialSeed = useMemo(
    () => seedMoistureReadingDraft(history, today, randomUUID),
    [history, today],
  );
  const saveDay = useSaveMoistureReadingDay(jobId, roomId);
  const deleteDay = useDeleteMoistureReadingDay(jobId, roomId);
  // An existing today is loaded on entry but remains switchable so users can
  // backfill another date. Choosing an existing date explicitly locks it.
  const [dateLocked, setDateLocked] = useState(false);
  const [currentDayExists, setCurrentDayExists] = useState(initialSeed.existingDay);
  const [formError, setFormError] = useState<string | null>(null);

  const {
    control,
    handleSubmit,
    setError,
    clearErrors,
    reset,
    getValues,
    formState: { isDirty },
  } = useForm<MoistureReadingDraft>({ defaultValues: initialSeed.draft });
  const { fields, append, remove } = useFieldArray({
    control,
    name: 'readings',
    keyName: 'formKey',
  });
  const { isSubmitting } = useFormState({ control });
  const isBusy = isSubmitting || saveDay.isPending || deleteDay.isPending;

  const seedDate = useCallback(
    (loggedDate: string) => {
      const seed = seedMoistureReadingDraft(history, loggedDate, randomUUID);
      reset(seed.draft);
      setDateLocked(seed.existingDay);
      setCurrentDayExists(seed.existingDay);
      setFormError(null);
      clearErrors();
    },
    [clearErrors, history, reset],
  );

  const handleDateChange = useCallback(
    (nextLoggedDate: string) => {
      const currentLoggedDate = getValues('loggedDate');
      if (nextLoggedDate === currentLoggedDate) return;

      if (isDirty) {
        Alert.alert('Discard changes?', 'Changing the date will replace this unsaved draft.', [
          { text: 'Keep Editing', style: 'cancel' },
          {
            text: 'Discard Changes',
            style: 'destructive',
            onPress: () => seedDate(nextLoggedDate),
          },
        ]);
        return;
      }

      seedDate(nextLoggedDate);
    },
    [getValues, isDirty, seedDate],
  );

  const onSubmit = useCallback(
    async (draft: MoistureReadingDraft) => {
      setFormError(null);
      clearErrors();

      if (currentDayExists && draft.readings.length === 0) {
        try {
          await deleteDay.mutateAsync(draft.loggedDate);
          reset(draft);
          onSaved();
        } catch {
          setFormError('The moisture readings could not be deleted. Please try again.');
        }
        return;
      }

      const result = buildMoistureReadingDayRequest(draft, {
        now: new Date(),
        timeZone,
      });
      if (!result.success) {
        for (const [field, message] of Object.entries(result.errors)) {
          if (!message) continue;
          if (field === 'readings') {
            setFormError(message);
            continue;
          }
          setError(field as FieldPath<MoistureReadingDraft>, {
            type: 'validate',
            message,
          });
        }
        return;
      }

      try {
        const savedDay = await saveDay.mutateAsync({
          loggedDate: result.loggedDate,
          request: result.request,
        });
        reset(moistureReadingDayToDraft(savedDay));
        setDateLocked(true);
        setCurrentDayExists(true);
        onSaved();
      } catch (error) {
        if (error instanceof ApiError && error.status === 409) {
          setFormError(error.detail ?? 'A material row is already used by another date.');
        } else {
          setFormError('The moisture readings could not be saved. Please try again.');
        }
      }
    },
    [clearErrors, currentDayExists, deleteDay, onSaved, reset, saveDay, setError, timeZone],
  );

  const submitForm = useCallback(() => {
    void handleSubmit(onSubmit)();
  }, [handleSubmit, onSubmit]);

  const saveActionOptions = useHeaderTextActionOptions({
    label: isSubmitting ? 'Saving…' : 'Save',
    accessibilityLabel: 'Save moisture readings',
    onPress: submitForm,
    disabled: isBusy,
  });

  useLayoutEffect(() => {
    navigation.setOptions({
      title: 'Add Readings',
      headerLeft: () => (
        <BackButton
          fallbackHref={`/jobs/${jobId}/rooms/${roomId}/moisture-readings`}
          label="Back"
        />
      ),
      ...saveActionOptions,
    });
  }, [jobId, navigation, roomId, saveActionOptions]);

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

  return (
    <>
      <Stack.Screen options={{ gestureEnabled: !isBusy }} />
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
          <View className="pt-4 mb-5">
            <Controller
              control={control}
              name="loggedDate"
              render={({ field: { value, onBlur }, fieldState: { error } }) => (
                <DateInput
                  label="Reading date"
                  value={value}
                  onChange={handleDateChange}
                  onBlur={onBlur}
                  error={error?.message}
                  disabled={dateLocked || isBusy}
                  maximumDate={new Date()}
                  clearable={false}
                />
              )}
            />
          </View>

          <MoistureReadingFields
            control={control}
            fields={fields}
            disabled={isBusy}
            onRemove={(index) => {
              clearErrors();
              setFormError(null);
              remove(index);
            }}
          />

          <Button
            variant="outline"
            size="sm"
            className="self-start mt-4"
            onPress={() => {
              clearErrors();
              setFormError(null);
              append({ id: randomUUID(), material: '', percentage: '' });
            }}
            disabled={isBusy}
            accessibilityLabel="Add material"
          >
            + Add Material
          </Button>

          {formError ? (
            <Text accessibilityRole="alert" className="text-caption text-destructive mt-4">
              {formError}
            </Text>
          ) : null}
        </ScrollView>
      </KeyboardAvoidingView>
    </>
  );
}
