import React from 'react';
import { TouchableOpacity, View } from 'react-native';
import { Text } from './text';

type ListItemProps = {
  title: React.ReactNode;
  subtitle?: string;
  leading?: React.ReactNode;
  trailing?: React.ReactNode;
  onPress?: () => void;
  accessibilityLabel?: string;
  className?: string;
};

export function ListItem({
  title,
  subtitle,
  leading,
  trailing,
  onPress,
  accessibilityLabel,
  className,
}: ListItemProps) {
  const sharedClassName = `flex-row items-center py-3 px-4 ${className ?? ''}`;

  const inner = (
    <>
      {leading ? <View className="mr-3">{leading}</View> : null}
      <View className="flex-1">
        <Text className="text-body font-medium text-foreground">{title}</Text>
        {subtitle ? (
          <Text className="text-caption text-muted-foreground mt-0.5">{subtitle}</Text>
        ) : null}
      </View>
      {trailing ? <View className="ml-3">{trailing}</View> : null}
      {onPress ? (
        <Text className="text-muted-foreground ml-2">›</Text>
      ) : null}
    </>
  );

  if (!onPress) {
    return <View className={sharedClassName}>{inner}</View>;
  }

  return (
    <TouchableOpacity
      className={sharedClassName}
      activeOpacity={0.7}
      onPress={onPress}
      accessibilityLabel={accessibilityLabel}
    >
      {inner}
    </TouchableOpacity>
  );
}
