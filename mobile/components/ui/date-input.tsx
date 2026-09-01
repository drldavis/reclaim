import { useCallback, useEffect, useRef, useState } from 'react';
import DateTimePicker, { DateTimePickerEvent } from '@react-native-community/datetimepicker';
import { Keyboard, Platform, Pressable, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { BottomSheetBackdrop, BottomSheetModal, BottomSheetView } from '@gorhom/bottom-sheet';
import type { BottomSheetBackdropProps } from '@gorhom/bottom-sheet';
import { useColorScheme } from 'nativewind';
import { useTheme } from '../../lib/theme-context';
import { Input } from './input';
import { Text } from './text';

type DateInputProps = {
  label?: string;
  value: string;
  onChange: (date: string) => void;
  onBlur?: () => void;
  error?: string;
  disabled?: boolean;
  maximumDate?: Date;
  clearable?: boolean;
};

export function formatDisplayDate(isoString: string): string {
  if (!isoString) return '';
  // Parse as UTC to avoid timezone offset shifting the date
  const [year, month, day] = isoString.split('-').map(Number);
  const date = new Date(year, month - 1, day);
  return date.toLocaleDateString('en-US', { year: 'numeric', month: 'long', day: 'numeric' });
}

function parsePickerDate(isoString: string): Date {
  if (!isoString) return new Date();
  const [year, month, day] = isoString.split('-').map(Number);
  return new Date(year, month - 1, day);
}

function toIsoDate(date: Date): string {
  return date.toLocaleDateString('en-CA'); // yields YYYY-MM-DD
}

export function DateInput({
  label,
  value,
  onChange,
  onBlur,
  error,
  disabled,
  maximumDate,
  clearable = true,
}: DateInputProps) {
  const t = useTheme();
  const { colorScheme } = useColorScheme();
  const { bottom } = useSafeAreaInsets();
  const sheetRef = useRef<BottomSheetModal>(null);
  const keyboardHideSubscriptionRef = useRef<ReturnType<typeof Keyboard.addListener> | null>(null);
  // iOS: the spinner edits a draft; any dismissal commits it, unless Clear ran.
  const [draft, setDraft] = useState<Date>(new Date());
  const clearedRef = useRef(false);
  // Android: the native dialog manages its own lifecycle, so keep the old flow.
  const [showAndroidPicker, setShowAndroidPicker] = useState(false);

  useEffect(
    () => () => {
      keyboardHideSubscriptionRef.current?.remove();
    },
    [],
  );

  const presentSheet = () => {
    sheetRef.current?.present();
  };

  const handlePress = () => {
    if (disabled) return;
    if (Platform.OS === 'android') {
      setShowAndroidPicker(true);
      return;
    }
    clearedRef.current = false;
    setDraft(parsePickerDate(value));

    if (!Keyboard.isVisible()) {
      presentSheet();
      return;
    }

    // BottomSheetModal's interactive keyboard handling can leave a dynamically
    // sized sheet in a temporary position. Wait until the form keyboard is gone
    // before presenting this picker, which has no text input of its own.
    keyboardHideSubscriptionRef.current?.remove();
    keyboardHideSubscriptionRef.current = Keyboard.addListener('keyboardDidHide', () => {
      keyboardHideSubscriptionRef.current?.remove();
      keyboardHideSubscriptionRef.current = null;
      presentSheet();
    });
    Keyboard.dismiss();
  };

  const handleAndroidChange = (_event: DateTimePickerEvent, selectedDate?: Date) => {
    setShowAndroidPicker(false);
    if (selectedDate) onChange(toIsoDate(selectedDate));
    onBlur?.();
  };

  const handleClear = () => {
    clearedRef.current = true;
    onChange('');
    sheetRef.current?.dismiss();
  };

  const handleDismiss = () => {
    if (!clearedRef.current) onChange(toIsoDate(draft));
    onBlur?.();
  };

  const renderBackdrop = useCallback(
    (props: BottomSheetBackdropProps) => (
      <BottomSheetBackdrop {...props} disappearsOnIndex={-1} appearsOnIndex={0} pressBehavior="close" />
    ),
    [],
  );

  const displayValue = formatDisplayDate(value);

  return (
    <>
      <Pressable
        onPress={handlePress}
        accessible
        accessibilityRole="button"
        accessibilityLabel={error ? `${label ?? 'Date'}. ${error}` : label}
        accessibilityValue={{ text: displayValue }}
        accessibilityState={{ disabled }}
      >
        <Input
          label={label}
          value={displayValue}
          placeholder="Select a date"
          editable={false}
          pointerEvents="none"
          error={error}
          disabled={disabled}
          accessibilityState={{ disabled }}
        />
      </Pressable>
      {Platform.OS === 'android' && showAndroidPicker && (
        <DateTimePicker
          mode="date"
          display="spinner"
          value={parsePickerDate(value)}
          onChange={handleAndroidChange}
          maximumDate={maximumDate}
        />
      )}
      {Platform.OS === 'ios' && (
        <BottomSheetModal
          ref={sheetRef}
          accessible={false}
          enableDynamicSizing
          onDismiss={handleDismiss}
          backdropComponent={renderBackdrop}
          enablePanDownToClose
          backgroundStyle={{ backgroundColor: t.card }}
          handleIndicatorStyle={{ backgroundColor: t.mutedForeground }}
        >
          <BottomSheetView style={{ paddingBottom: Math.max(bottom, 24) }}>
            <View className="flex-row items-center justify-between px-4 pb-1">
              {clearable ? (
                <Pressable onPress={handleClear} hitSlop={8} disabled={!value} className={value ? '' : 'opacity-0'}>
                  <Text className="text-body text-destructive">Clear</Text>
                </Pressable>
              ) : (
                <View className="w-11" />
              )}
              {label ? <Text className="text-body font-semibold">{label}</Text> : null}
              <Pressable onPress={() => sheetRef.current?.dismiss()} hitSlop={8}>
                <Text className="text-body font-semibold text-primary">Done</Text>
              </Pressable>
            </View>
            <DateTimePicker
              mode="date"
              display="spinner"
              value={draft}
              maximumDate={maximumDate}
              onChange={(_event: DateTimePickerEvent, selectedDate?: Date) => {
                if (selectedDate) setDraft(selectedDate);
              }}
              themeVariant={colorScheme === 'dark' ? 'dark' : 'light'}
              style={{ alignSelf: 'center' }}
            />
          </BottomSheetView>
        </BottomSheetModal>
      )}
    </>
  );
}
