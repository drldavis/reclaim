import type { Meta, StoryObj } from '@storybook/react-native';
import { View } from 'react-native';
import { Card, CardContent, CardHeader, CardTitle } from './card';
import { Text } from './text';

const meta: Meta = { title: 'UI/Card' };
export default meta;

export const Default: StoryObj = {
  render: () => (
    <Card>
      <CardHeader>
        <CardTitle>Kitchen</CardTitle>
      </CardHeader>
      <CardContent>
        <Text className="text-muted-foreground">4 items</Text>
      </CardContent>
    </Card>
  ),
};

export const WithAccent: StoryObj = {
  render: () => (
    <Card accent>
      <CardHeader>
        <CardTitle>Living Room</CardTitle>
      </CardHeader>
      <CardContent>
        <Text className="text-muted-foreground">2 items</Text>
      </CardContent>
    </Card>
  ),
};

export const Selected: StoryObj = {
  render: () => (
    <Card selected>
      <CardHeader>
        <CardTitle>Bedroom</CardTitle>
      </CardHeader>
      <CardContent>
        <Text className="text-muted-foreground">1 item selected</Text>
      </CardContent>
    </Card>
  ),
};

export const AllStates: StoryObj = {
  render: () => (
    <View className="gap-3">
      <Card>
        <CardHeader><CardTitle>Default</CardTitle></CardHeader>
        <CardContent><Text className="text-muted-foreground text-footnote">No decoration</Text></CardContent>
      </Card>
      <Card accent>
        <CardHeader><CardTitle>Accent</CardTitle></CardHeader>
        <CardContent><Text className="text-muted-foreground text-footnote">Top amber stripe</Text></CardContent>
      </Card>
      <Card selected>
        <CardHeader><CardTitle>Selected</CardTitle></CardHeader>
        <CardContent><Text className="text-muted-foreground text-footnote">Left amber stripe + tint</Text></CardContent>
      </Card>
    </View>
  ),
};
