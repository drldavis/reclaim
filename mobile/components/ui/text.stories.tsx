import type { Meta, StoryObj } from '@storybook/react-native';
import { View } from 'react-native';
import { Text } from './text';

const meta: Meta = { title: 'UI/Text' };
export default meta;

export const Scale: StoryObj = {
  render: () => (
    <View className="gap-2">
      <Text className="text-display font-bold">Display</Text>
      <Text className="text-h1 font-semibold">H1 — Screen heading</Text>
      <Text className="text-h2 font-semibold">H2 — Section heading</Text>
      <Text className="text-h3 font-medium">H3 — Sub-section</Text>
      <Text className="text-base">Body text</Text>
      <Text className="text-small text-muted-foreground">Small — secondary label</Text>
      <Text className="text-micro text-muted-foreground uppercase tracking-wider">Micro — badge / label</Text>
      <Text className="text-mono font-sans">Mono — 15px quantity field</Text>
    </View>
  ),
};
