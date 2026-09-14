import { Platform, View } from 'react-native';
import type { HumidityReadingField, HumidityReadingLocation } from '../lib/humidityReadings';
import { Input, NumericKeyboardAccessory } from './ui';

type HumidityReadingInputProps = {
  location: HumidityReadingLocation;
  reading: HumidityReadingField;
  label: string;
  accessibilityLabel: string;
  value: string;
  error?: string;
  disabled?: boolean;
  onChangeText: (value: string) => void;
  onBlur: () => void;
};

const accessoryId = (location: HumidityReadingLocation, reading: HumidityReadingField) =>
  `humidity-${location}-${reading}-accessory`;

const temperatureDraftPattern = /^-?\d*(?:\.\d*)?$/;

export function HumidityReadingInput({
  location,
  reading,
  label,
  accessibilityLabel,
  value,
  error,
  disabled,
  onChangeText,
  onBlur,
}: HumidityReadingInputProps) {
  const inputAccessoryViewID = accessoryId(location, reading);
  const updateDraft = (nextValue: string) => {
    if (reading === 'temperature' && !temperatureDraftPattern.test(nextValue)) {
      return;
    }
    onChangeText(nextValue);
  };

  return (
    <View className="flex-1 min-w-[96px]">
      <Input
        label={label}
        accessibilityLabel={accessibilityLabel}
        value={value}
        error={error}
        disabled={disabled}
        onChangeText={updateDraft}
        onBlur={onBlur}
        keyboardType={reading === 'temperature' ? 'numbers-and-punctuation' : 'decimal-pad'}
        autoCapitalize="none"
        autoCorrect={false}
        inputAccessoryViewID={Platform.OS === 'ios' ? inputAccessoryViewID : undefined}
      />
      <NumericKeyboardAccessory
        nativeID={inputAccessoryViewID}
        accessibilityLabel={`Done editing ${accessibilityLabel}`}
      />
    </View>
  );
}
