import { View } from 'react-native';
import { Text } from './text';

type BadgeVariant = 'default' | 'secondary' | 'destructive' | 'success' | 'warning' | 'info' | 'violet';

type VariantConfig = { container: string; text: string; dot?: string };

const variantClasses: Record<BadgeVariant, VariantConfig> = {
  default:     { container: 'bg-primary',                                      text: 'text-primary-foreground' },
  secondary:   { container: 'bg-hint/15 border border-hint/25',                text: 'text-hint',        dot: 'bg-hint' },
  destructive: { container: 'bg-destructive/15 border border-destructive/25',  text: 'text-destructive', dot: 'bg-destructive' },
  success:     { container: 'bg-success/15 border border-success/25',          text: 'text-success',     dot: 'bg-success' },
  warning:     { container: 'bg-warning/15 border border-warning/25',          text: 'text-warning',     dot: 'bg-warning' },
  info:        { container: 'bg-info/15 border border-info/25',                text: 'text-info',        dot: 'bg-info' },
  violet:      { container: 'bg-violet/15 border border-violet/25',            text: 'text-violet',      dot: 'bg-violet' },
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
  const { container, text, dot } = variantClasses[variant];
  return (
    <View className={`flex-row items-center gap-1.5 rounded-full px-2.5 py-1 self-start ${container} ${className ?? ''}`}>
      {dot && <View className={`w-1.5 h-1.5 rounded-full ${dot}`} />}
      <Text className={`text-xs font-semibold ${text}`}>{children}</Text>
    </View>
  );
}
