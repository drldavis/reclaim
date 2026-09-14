import { useEffect, useRef, useState } from 'react';
import DateTimePicker, { DateTimePickerEvent } from '@react-native-community/datetimepicker';
import { Keyboard, Platform, Pressable, View } from 'react-native';
import { useColorScheme } from 'nativewind';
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
  const { colorScheme } = useColorScheme();
  const keyboardHideSubscriptionRef = useRef<ReturnType<typeof Keyboard.addListener> | null>(null);
  const [draft, setDraft] = useState<Date>(new Date());
  const [isPickerVisible, setPickerVisible] = useState(false);

  useEffect(
    () => () => {
      keyboardHideSubscriptionRef.current?.remove();
    },
    [],
  );

  const handlePress = () => {
    if (disabled) return;
    if (Platform.OS === 'android') {
      setPickerVisible(true);
      return;
    }
    setDraft(parsePickerDate(value));

    if (!Keyboard.isVisible()) {
      setPickerVisible(true);
      return;
    }

    // Let the text keyboard finish closing before the inline picker expands the
    // form. Running both layout changes together can leave the picker partially
    // outside the visible scroll area.
    keyboardHideSubscriptionRef.current?.remove();
    keyboardHideSubscriptionRef.current = Keyboard.addListener('keyboardDidHide', () => {
      keyboardHideSubscriptionRef.current?.remove();
      keyboardHideSubscriptionRef.current = null;
      setPickerVisible(true);
    });
    Keyboard.dismiss();
  };

  const handleAndroidChange = (_event: DateTimePickerEvent, selectedDate?: Date) => {
    setPickerVisible(false);
    if (selectedDate) onChange(toIsoDate(selectedDate));
    onBlur?.();
  };

  const handleClear = () => {
    onChange('');
    setPickerVisible(false);
    onBlur?.();
  };

  const handleDone = () => {
    onChange(toIsoDate(draft));
    setPickerVisible(false);
    onBlur?.();
  };

  const displayValue = formatDisplayDate(value);

  return (
    <>
      <Pressable
        onPress={handlePress}
        accessible
        accessibilityRole="button"
        accessibilityLabel={error ? `${label ?? 'Date'}. ${error}` : label}
        accessibilityValue={{ text: displayValue }}
        accessibilityState={{ disabled, expanded: isPickerVisible }}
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
      {Platform.OS === 'android' && isPickerVisible && (
        <DateTimePicker
          mode="date"
          display="spinner"
          value={parsePickerDate(value)}
          onChange={handleAndroidChange}
          maximumDate={maximumDate}
        />
      )}
      {Platform.OS === 'ios' && isPickerVisible && (
        <View className="mt-2 overflow-hidden rounded-xl border border-border bg-card">
          <View className="flex-row items-center justify-between px-4 pt-3 pb-1">
            {clearable ? (
              <Pressable
                onPress={handleClear}
                hitSlop={8}
                disabled={!value}
                className={value ? '' : 'opacity-0'}
              >
                <Text className="text-body text-destructive">Clear</Text>
              </Pressable>
            ) : (
              <View className="w-11" />
            )}
            {label ? <Text className="text-body font-semibold">{label}</Text> : null}
            <Pressable
              onPress={handleDone}
              hitSlop={8}
              accessibilityRole="button"
              accessibilityLabel={`Done selecting ${label ?? 'date'}`}
            >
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
        </View>
      )}
    </>
  );
}
