import { View } from 'react-native';
import { Text } from './text';

type BadgeVariant = 'default' | 'secondary' | 'destructive' | 'success' | 'warning' | 'info' | 'violet';

type VariantConfig = { container: string; text: string };

const variantClasses: Record<BadgeVariant, VariantConfig> = {
  default:     { container: 'bg-primary',                                      text: 'text-primary-foreground' },
  secondary:   { container: 'bg-hint/15 border border-hint/25',                text: 'text-hint' },
  destructive: { container: 'bg-destructive/15 border border-destructive/25',  text: 'text-destructive' },
  success:     { container: 'bg-success/15 border border-success/25',          text: 'text-success' },
  warning:     { container: 'bg-warning/15 border border-warning/25',          text: 'text-warning' },
  info:        { container: 'bg-info/15 border border-info/25',                text: 'text-info' },
  violet:      { container: 'bg-violet/15 border border-violet/25',            text: 'text-violet' },
};

export function Badge({
  children,
  variant = 'default',
  className,
}: {
  children: string;
  variant?: BadgeVariant;
  className?: string;
}) {
  const { container, text } = variantClasses[variant];
  return (
    <View className={`flex-row items-center rounded-full px-2 py-0.5 self-start ${container} ${className ?? ''}`}>
      <Text className={`text-micro font-semibold uppercase ${text}`}>{children}</Text>
    </View>
  );
}
