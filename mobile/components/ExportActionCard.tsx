import { ActivityIndicator, TouchableOpacity, View } from 'react-native';
import { useTheme } from '../lib/theme-context';
import { Text } from './ui';

type ExportActionCardProps = {
  /** Verb-first, so the card reads as a command rather than a thing to open. */
  title: string;
  /**
   * Only set this when it changes what the user would do — a slow export worth
   * waiting on, say. Standing state that informs no decision belongs nowhere.
   */
  subtitle?: string;
  /** `primary` takes the screen's single amber fill; everything else is outline. */
  variant?: 'primary' | 'secondary';
  isRunning?: boolean;
  isDisabled?: boolean;
  onPress: () => void;
};

/**
 * A whole-card button for one export artifact. Deliberately carries no
 * disclosure chevron: this performs the export in place, it does not navigate,
 * and the chevron would promise a screen that never arrives.
 */
export function ExportActionCard({
  title,
  subtitle,
  variant = 'secondary',
  isRunning = false,
  isDisabled = false,
  onPress,
}: ExportActionCardProps) {
  const colors = useTheme();
  const isPrimary = variant === 'primary';
  // Only the *other* card dims while an export runs: the one doing the work
  // stays at full strength so its spinner reads as busy, not unavailable.
  const isDimmed = isDisabled && !isRunning;

  return (
    <TouchableOpacity
      accessibilityRole="button"
      accessibilityState={{ disabled: isDisabled, busy: isRunning }}
      disabled={isDisabled}
      activeOpacity={0.8}
      onPress={onPress}
      className={`flex-row items-center rounded-xl px-4 py-3.5 ${
        isPrimary ? 'bg-primary' : 'border border-primary bg-background'
      } ${isDimmed ? 'opacity-40' : ''}`}
      // Matches the primary Button's amber glow so the two read as the same
      // level of emphasis.
      style={
        isPrimary
          ? {
              shadowColor: colors.primary,
              shadowOffset: { width: 0, height: 0 },
              shadowOpacity: 0.5,
              shadowRadius: 10,
            }
          : undefined
      }
    >
      <View className="flex-1">
        <Text
          className={`text-body font-semibold ${
            isPrimary ? 'text-primary-foreground' : 'text-primary'
          }`}
        >
          {title}
        </Text>
        {subtitle && (
          <Text
            className={`text-footnote mt-0.5 ${
              isPrimary ? 'text-primary-foreground/70' : 'text-muted-foreground'
            }`}
          >
            {subtitle}
          </Text>
        )}
      </View>
      {isRunning && (
        <ActivityIndicator
          className="ml-3"
          color={isPrimary ? colors.primaryForeground : colors.primary}
        />
      )}
    </TouchableOpacity>
  );
}
