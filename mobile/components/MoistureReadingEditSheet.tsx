import { Ionicons } from '@expo/vector-icons';
import {
  BottomSheetBackdrop,
  BottomSheetFooter,
  BottomSheetModal,
  BottomSheetTextInput,
  BottomSheetView,
} from '@gorhom/bottom-sheet';
import type { BottomSheetBackdropProps, BottomSheetFooterProps } from '@gorhom/bottom-sheet';
import { useCallback, useEffect, useId, useRef, useState } from 'react';
import { Alert, Platform, Pressable, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { resolveDeviceTimeZone } from '../lib/dates';
import { useDeleteMoistureReadingDay } from '../lib/hooks/useDeleteMoistureReadingDay';
import { useSaveMoistureReadingDay } from '../lib/hooks/useSaveMoistureReadingDay';
import {
  buildMoistureReadingDayRequest,
  type MoistureReading,
  type MoistureReadingDay,
  type MoistureReadingDraft,
} from '../lib/moistureReadings';
import { useTheme } from '../lib/theme-context';
import { Button, NumericKeyboardAccessory, Text, formatDisplayDate } from './ui';

type MoistureReadingEditSheetProps = {
  jobId: string;
  roomId: string;
  selection: {
    day: MoistureReadingDay;
    reading: MoistureReading;
    position: number;
  } | null;
  onClose: () => void;
};

type ReadingDraft = {
  material: string;
  percentage: string;
};

const emptyDraft: ReadingDraft = { material: '', percentage: '' };

export function MoistureReadingEditSheet({
  jobId,
  roomId,
  selection,
  onClose,
}: MoistureReadingEditSheetProps) {
  const ref = useRef<BottomSheetModal>(null);
  const percentageInputAccessoryViewID = `moisture-edit-${useId()}-accessory`;
  const colors = useTheme();
  const { bottom } = useSafeAreaInsets();
  const saveDay = useSaveMoistureReadingDay(jobId, roomId);
  const deleteDay = useDeleteMoistureReadingDay(jobId, roomId);
  const [draft, setDraft] = useState<ReadingDraft>(emptyDraft);
  const [materialError, setMaterialError] = useState<string | null>(null);
  const [percentageError, setPercentageError] = useState<string | null>(null);
  const [formError, setFormError] = useState<string | null>(null);
  const [isWorking, setIsWorking] = useState(false);
  const day = selection?.day ?? null;
  const reading = selection?.reading ?? null;
  const position = selection?.position ?? 0;

  useEffect(() => {
    if (reading) {
      setDraft({
        material: reading.material,
        percentage: reading.percentage === null ? '' : String(reading.percentage),
      });
      setMaterialError(null);
      setPercentageError(null);
      setFormError(null);
      setIsWorking(false);
      ref.current?.present();
    } else {
      ref.current?.dismiss();
    }
  }, [reading]);

  const completeDraft = useCallback((): MoistureReadingDraft | null => {
    if (!day || !reading) return null;
    return {
      loggedDate: day.logged_date,
      readings: day.readings.map((item) => {
        const isSelectedReading = item.id === reading.id;
        const savedPercentage = item.percentage === null ? '' : String(item.percentage);

        return {
          id: item.id,
          material: isSelectedReading ? draft.material : item.material,
          percentage: isSelectedReading ? draft.percentage : savedPercentage,
        };
      }),
    };
  }, [day, draft.material, draft.percentage, reading]);

  const handleSave = useCallback(async () => {
    const dayDraft = completeDraft();
    if (!dayDraft || !day) return;

    setMaterialError(null);
    setPercentageError(null);
    setFormError(null);
    const result = buildMoistureReadingDayRequest(dayDraft, {
      now: new Date(),
      timeZone: resolveDeviceTimeZone(),
    });
    if (!result.success) {
      const index = position - 1;
      setMaterialError(result.errors[`readings.${index}.material`] ?? null);
      setPercentageError(result.errors[`readings.${index}.percentage`] ?? null);
      if (
        !result.errors[`readings.${index}.material`] &&
        !result.errors[`readings.${index}.percentage`]
      ) {
        setFormError('The moisture reading is invalid.');
      }
      return;
    }

    setIsWorking(true);
    try {
      await saveDay.mutateAsync({ loggedDate: day.logged_date, request: result.request });
      onClose();
    } catch {
      setFormError('The moisture reading could not be saved. Please try again.');
      setIsWorking(false);
    }
  }, [completeDraft, day, onClose, position, saveDay]);

  const handleDelete = useCallback(() => {
    if (!day || !reading) return;
    Alert.alert('Delete moisture reading?', `Remove "${reading.material}" from this date?`, [
      { text: 'Cancel', style: 'cancel' },
      {
        text: 'Delete',
        style: 'destructive',
        onPress: async () => {
          const remaining = day.readings.filter((item) => item.id !== reading.id);
          setFormError(null);
          setIsWorking(true);
          try {
            if (remaining.length === 0) {
              await deleteDay.mutateAsync(day.logged_date);
            } else {
              await saveDay.mutateAsync({
                loggedDate: day.logged_date,
                request: {
                  time_zone: resolveDeviceTimeZone(),
                  readings: remaining,
                },
              });
            }
            onClose();
          } catch {
            setFormError('The moisture reading could not be deleted. Please try again.');
            setIsWorking(false);
          }
        },
      },
    ]);
  }, [day, deleteDay, onClose, reading, saveDay]);

  const renderBackdrop = useCallback(
    (props: BottomSheetBackdropProps) => (
      <BottomSheetBackdrop
        {...props}
        disappearsOnIndex={-1}
        appearsOnIndex={0}
        pressBehavior={isWorking ? 'none' : 'close'}
      />
    ),
    [isWorking],
  );

  const renderFooter = useCallback(
    (props: BottomSheetFooterProps) => (
      <BottomSheetFooter {...props}>
        <View
          className="px-4 pt-3"
          style={{ paddingBottom: Math.max(bottom, 24), backgroundColor: colors.card }}
        >
          <Button
            onPress={() => void handleSave()}
            loading={isWorking}
            accessibilityLabel="Save moisture reading"
          >
            Save
          </Button>
        </View>
      </BottomSheetFooter>
    ),
    [bottom, colors.card, handleSave, isWorking],
  );

  const inputStyle = (error: string | null) => ({
    borderWidth: 1,
    borderColor: error ? colors.destructive : colors.border,
    borderRadius: 12,
    paddingHorizontal: 12,
    paddingVertical: 12,
    color: colors.foreground,
    backgroundColor: colors.muted,
    fontSize: 16,
  });

  return (
    <BottomSheetModal
      ref={ref}
      accessible={false}
      enableDynamicSizing
      onDismiss={onClose}
      backdropComponent={renderBackdrop}
      footerComponent={renderFooter}
      enablePanDownToClose={!isWorking}
      keyboardBehavior="interactive"
      keyboardBlurBehavior="restore"
      backgroundStyle={{ backgroundColor: colors.card }}
      handleIndicatorStyle={{ backgroundColor: colors.mutedForeground }}
    >
      <BottomSheetView style={{ paddingBottom: Math.max(bottom, 24) + 80 }}>
        <View className="flex-row items-center justify-between px-4 py-3 border-b border-border">
          <View>
            <Text className="text-subhead font-bold">Edit Moisture Reading</Text>
            <Text
              accessibilityLabel={`Reading date ${day ? formatDisplayDate(day.logged_date) : ''}`}
              className="text-caption text-muted-foreground mt-0.5"
            >
              {day ? formatDisplayDate(day.logged_date) : ''}
            </Text>
          </View>
          <Pressable
            onPress={handleDelete}
            disabled={isWorking}
            accessibilityRole="button"
            accessibilityLabel="Delete moisture reading"
            className="w-9 h-9 rounded-full bg-muted items-center justify-center"
          >
            <Ionicons name="trash-outline" size={18} color={colors.destructive} />
          </Pressable>
        </View>

        <View className="px-4 pt-4 gap-4">
          <View className="gap-1">
            <Text className="text-micro text-hint">Material</Text>
            <BottomSheetTextInput
              value={draft.material}
              onChangeText={(material) => {
                setDraft((current) => ({ ...current, material }));
                setMaterialError(null);
                setFormError(null);
              }}
              editable={!isWorking}
              accessibilityLabel="Edit material"
              style={inputStyle(materialError)}
              placeholderTextColor={colors.foregroundHint}
            />
            {materialError ? (
              <Text accessibilityRole="alert" className="text-caption text-destructive">
                {materialError}
              </Text>
            ) : null}
          </View>

          <View className="gap-1">
            <Text className="text-micro text-hint">Moisture percentage</Text>
            <BottomSheetTextInput
              value={draft.percentage}
              onChangeText={(percentage) => {
                setDraft((current) => ({ ...current, percentage }));
                setPercentageError(null);
                setFormError(null);
              }}
              editable={!isWorking}
              accessibilityLabel="Edit percentage"
              keyboardType="decimal-pad"
              inputAccessoryViewID={
                Platform.OS === 'ios' ? percentageInputAccessoryViewID : undefined
              }
              placeholder="Optional"
              style={inputStyle(percentageError)}
              placeholderTextColor={colors.foregroundHint}
            />
            {percentageError ? (
              <Text accessibilityRole="alert" className="text-caption text-destructive">
                {percentageError}
              </Text>
            ) : null}
            <NumericKeyboardAccessory
              nativeID={percentageInputAccessoryViewID}
              accessibilityLabel="Done editing moisture percentage"
            />
          </View>

          {formError ? (
            <Text accessibilityRole="alert" className="text-caption text-destructive">
              {formError}
            </Text>
          ) : null}
        </View>
      </BottomSheetView>
    </BottomSheetModal>
  );
}
