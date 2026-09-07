import type { NativeStackNavigationOptions } from '@react-navigation/native-stack';
import { useMemo } from 'react';
import { Pressable } from 'react-native';
import { useTheme } from '../../lib/theme-context';
import { Text } from './text';

const fallbackActionStyle = {
  alignItems: 'center' as const,
  justifyContent: 'center' as const,
  minWidth: 80,
  minHeight: 44,
  paddingHorizontal: 8,
};

type HeaderTextActionOptions = Pick<
  NativeStackNavigationOptions,
  'headerRight' | 'unstable_headerRightItems'
>;

type HeaderTextAction = {
  label: string;
  accessibilityLabel: string;
  onPress: () => void;
  disabled?: boolean;
};

/**
 * Builds one text-header action for both native iOS headers and the custom
 * header renderer used on other platforms.
 */
export function useHeaderTextActionOptions({
  label,
  accessibilityLabel,
  onPress,
  disabled = false,
}: HeaderTextAction): HeaderTextActionOptions {
  const colors = useTheme();

  return useMemo<HeaderTextActionOptions>(
    () => ({
      headerRight: () => (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={accessibilityLabel}
          onPress={onPress}
          disabled={disabled}
          style={fallbackActionStyle}
        >
          <Text
            className={`text-body font-semibold text-center ${
              disabled ? 'text-hint' : 'text-primary'
            }`}
          >
            {label}
          </Text>
        </Pressable>
      ),
      // iOS native items retain their system background and alignment when a
      // navigation guard refreshes the screen's options after form edits.
      unstable_headerRightItems: () => [
        {
          type: 'button',
          label,
          variant: 'plain',
          tintColor: colors.primary,
          labelStyle: { fontWeight: '600' },
          disabled,
          accessibilityLabel,
          onPress,
        },
      ],
    }),
    [accessibilityLabel, colors.primary, disabled, label, onPress],
  );
}
