import type { Meta, StoryObj } from '@storybook/react-native';
import { View } from 'react-native';
import { ListCard } from './list-card';
import { Separator } from './separator';
import { Text } from './text';

const meta: Meta = { title: 'UI/ListCard' };
export default meta;

export const Rows: StoryObj = {
  render: () => (
    <ListCard>
      {['Kitchen', 'Living Room', 'Garage'].map((name, index) => (
        <View key={name}>
          {index > 0 && <Separator />}
          <View className="px-4 py-4">
            <Text className="text-body font-semibold text-foreground">{name}</Text>
          </View>
        </View>
      ))}
    </ListCard>
  ),
};

export const Padded: StoryObj = {
  render: () => (
    <ListCard className="px-4 py-3">
      <Text className="text-body text-foreground">Static content card</Text>
    </ListCard>
  ),
};
