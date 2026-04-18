import '../global.css';
import type { Preview } from '@storybook/react-native';
import { View } from 'react-native';

const preview: Preview = {
  decorators: [
    (Story) => (
      <View className="flex-1 bg-background p-6 justify-center">
        <Story />
      </View>
    ),
  ],
};

export default preview;
