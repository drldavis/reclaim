import React from 'react';
import { View } from 'react-native';
import { Text } from './text';
import { Button } from './button';

type EmptyStateProps = {
  icon?: React.ReactNode;
  title: string;
  subtitle?: string;
  action?: {
    label: string;
    onPress: () => void;
  };
  className?: string;
};

export function EmptyState({ icon, title, subtitle, action, className }: EmptyStateProps) {
  return (
    <View className={`flex-1 items-center justify-center gap-3 px-8 ${className ?? ''}`}>
      {icon ? <View className="mb-2">{icon}</View> : null}
      <Text className="text-title font-semibold text-foreground text-center">{title}</Text>
      {subtitle ? (
        <Text className="text-body text-muted-foreground text-center">{subtitle}</Text>
      ) : null}
      {action ? (
        <View className="mt-2 w-full">
          <Button onPress={action.onPress}>{action.label}</Button>
        </View>
      ) : null}
    </View>
  );
}
