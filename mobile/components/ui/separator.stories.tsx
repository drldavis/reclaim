import type { Meta, StoryObj } from '@storybook/react-native';
import { View } from 'react-native';
import { Separator } from './separator';
import { Text } from './text';

const meta: Meta = { title: 'UI/Separator' };
export default meta;

export const Default: StoryObj = {
  render: () => (
    <View className="gap-4">
      <Text>Above</Text>
      <Separator />
      <Text>Below</Text>
    </View>
  ),
};
