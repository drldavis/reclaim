import { useState } from 'react';
import { ActivityIndicator, TouchableOpacity, TouchableOpacityProps, View } from 'react-native';
import { useTheme } from '../../lib/theme-context';
import { Text } from './text';

type ButtonVariant = 'default' | 'outline' | 'ghost' | 'destructive';
type ButtonSize = 'default' | 'sm' | 'lg';

type ButtonProps = TouchableOpacityProps & {
  variant?: ButtonVariant;
  size?: ButtonSize;
  loading?: boolean;
  forcedPressed?: boolean;
  children: string;
};

const sizeClasses: Record<ButtonSize, { container: string; text: string }> = {
  sm:      { container: 'px-3 py-2 rounded-xl', text: 'text-caption' },
  default: { container: 'px-4 py-3 rounded-xl', text: 'text-body' },
  lg:      { container: 'px-6 py-4 rounded-xl', text: 'text-subhead' },
};

export function Button({
  variant = 'default',
  size = 'default',
  loading = false,
  forcedPressed = false,
  disabled,
  className,
  onPressIn,
  onPressOut,
  children,
  ...props
}: ButtonProps) {
  const t = useTheme();
  const [pressed, setPressed] = useState(false);
  const { container: sizeContainer, text: sizeText } = sizeClasses[size];
  const isDisabled = disabled || loading;
  const effectivePressed = forcedPressed || pressed;

  const containerClass = (): string => {
    switch (variant) {
      case 'default':     return 'bg-primary';
      case 'outline':     return 'border border-primary bg-background';
      case 'ghost':       return 'border-0';
      // Ghost at rest, filled only while pressed — the friction that keeps a
      // destructive action from reading as the screen's primary button.
      case 'destructive': return effectivePressed
        ? 'bg-destructive-active border border-destructive-active'
        : 'bg-transparent border border-destructive-border';
      default:            return '';
    }
  };

  const textClass = (): string => {
    switch (variant) {
      case 'default':     return 'text-primary-foreground font-semibold';
      case 'outline':     return 'text-primary font-semibold';
      case 'ghost':       return 'text-muted-foreground';
      case 'destructive': return effectivePressed
        ? 'text-destructive-foreground font-semibold'
        : 'text-destructive font-semibold';
      default:            return '';
    }
  };

  const indicatorColor = () => {
    switch (variant) {
      case 'default':     return t.primaryForeground;
      case 'outline':     return t.primary;
      case 'ghost':       return t.mutedForeground;
      case 'destructive': return effectivePressed
        ? t.destructiveForeground
        : t.destructive;
    }
  };

  return (
    <TouchableOpacity
      className={`items-center justify-center ${containerClass()} ${sizeContainer} ${loading ? 'opacity-75' : disabled ? 'opacity-35' : ''} ${className ?? ''}`}
      style={variant === 'default' ? {
        shadowColor: t.primary,
        shadowOffset: { width: 0, height: 0 },
        shadowOpacity: 0.5,
        shadowRadius: 10,
      } : undefined}
      disabled={isDisabled}
      activeOpacity={variant === 'destructive' ? 1 : 0.8}
      onPressIn={(e) => { if (variant === 'destructive') setPressed(true); onPressIn?.(e); }}
      onPressOut={(e) => { if (variant === 'destructive') setPressed(false); onPressOut?.(e); }}
      {...props}
    >
      {loading ? (
        <View className="flex-row items-center gap-2">
          <ActivityIndicator color={indicatorColor()} />
          <Text className={`${textClass()} ${sizeText}`}>{children}</Text>
        </View>
      ) : (
        <Text className={`${textClass()} ${sizeText}`}>{children}</Text>
      )}
    </TouchableOpacity>
  );
}
