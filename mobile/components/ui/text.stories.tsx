import type { Meta, StoryObj } from '@storybook/react-native';
import { View } from 'react-native';
import { Text } from './text';

const meta: Meta = { title: 'UI/Text' };
export default meta;

export const Scale: StoryObj = {
  render: () => (
    <View className="gap-2">
      <Text className="text-2xl font-bold">Heading</Text>
      <Text className="text-lg font-semibold">Subheading</Text>
      <Text className="text-base">Body text</Text>
      <Text className="text-sm text-muted-foreground">Caption / helper text</Text>
      <Text className="text-xs text-muted-foreground uppercase tracking-wide">Label</Text>
    </View>
  ),
};
