import { useState } from 'react';
import DateTimePicker, { DateTimePickerEvent } from '@react-native-community/datetimepicker';
import { Pressable } from 'react-native';
import { Input } from './input';

type DateInputProps = {
  label?: string;
  value: string;
  onChange: (date: string) => void;
  onBlur?: () => void;
  error?: string;
  disabled?: boolean;
};

function formatDisplayDate(isoString: string): string {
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

export function DateInput({ label, value, onChange, onBlur, error, disabled }: DateInputProps) {
  const [showPicker, setShowPicker] = useState(false);

  const handlePress = () => {
    if (!disabled) setShowPicker(true);
  };

  const handleChange = (_event: DateTimePickerEvent, selectedDate?: Date) => {
    setShowPicker(false);
    if (selectedDate) {
      const iso = selectedDate.toLocaleDateString('en-CA'); // yields YYYY-MM-DD
      onChange(iso);
    }
    onBlur?.();
  };

  const displayValue = formatDisplayDate(value);

  return (
    <>
      <Pressable onPress={handlePress}>
        <Input
          label={label}
          value={displayValue}
          placeholder="Select a date"
          editable={false}
          pointerEvents="none"
          error={error}
          disabled={disabled}
        />
      </Pressable>
      {showPicker && (
        <DateTimePicker
          mode="date"
          display="spinner"
          value={parsePickerDate(value)}
          onChange={handleChange}
        />
      )}
    </>
  );
}
