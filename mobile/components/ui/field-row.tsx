import type { ReactNode } from 'react';
import { TextInput, type TextInputProps, View } from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import { useTheme } from '../../lib/theme-context';
import { Text } from './text';

type Props = {
  label: string;
  value: string;
  placeholder?: string;
  onChangeText?: (v: string) => void;
  onBlur?: (value: string) => void;
  last?: boolean;
  keyboardType?: TextInputProps['keyboardType'];
  saving?: boolean;
  saved?: boolean;
  readOnly?: boolean;
  locked?: boolean;
  leading?: ReactNode;
};

export function FieldRow({
  label,
  value,
  placeholder,
  onChangeText,
  onBlur,
  last = false,
  keyboardType,
  saving = false,
  saved = false,
  readOnly = false,
  locked = false,
  leading,
}: Props) {
  const theme = useTheme();

  return (
    <View className={`flex-row items-center px-4 py-3 ${last ? '' : 'border-b border-border'}`}>
      {leading && <View className="mr-3 shrink-0">{leading}</View>}
      <Text className="text-footnote text-hint w-28 shrink-0">{label}</Text>
      {readOnly ? (
        <>
          <Text className={`flex-1 text-body ${value ? 'text-foreground' : 'text-hint'}`}>
            {value || '—'}
          </Text>
          {locked && (
            <Ionicons name="lock-closed" size={14} color={theme.foregroundHint} />
          )}
        </>
      ) : (
        <>
          <TextInput
            className="flex-1 text-body text-foreground"
            value={value}
            placeholder={placeholder}
            placeholderTextColor={theme.foregroundHint}
            onChangeText={onChangeText}
            onBlur={() => onBlur?.(value)}
            keyboardType={keyboardType}
            autoCorrect={false}
          />
          {saving && (
            <Text className="text-micro text-hint ml-2 shrink-0">saving…</Text>
          )}
          {saved && !saving && (
            <View className="ml-2 w-4 h-4 rounded-full bg-success/15 items-center justify-center shrink-0">
              <Text className="text-success" style={{ fontSize: 9, lineHeight: 12 }}>✓</Text>
            </View>
          )}
        </>
      )}
    </View>
  );
}
