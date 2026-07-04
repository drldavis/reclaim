import { View, ViewProps } from 'react-native';
import { cn } from '../../lib/cn';

export function ListCard({ className, children, ...props }: ViewProps) {
  return (
    <View
      className={cn('bg-card rounded-2xl border border-border overflow-hidden', className)}
      {...props}
    >
      {children}
    </View>
  );
}
