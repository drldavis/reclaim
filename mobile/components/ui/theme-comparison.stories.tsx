import type { Meta } from '@storybook/react-native';
import { ScrollView, View } from 'react-native';
import { dark } from '../../lib/colors';
import { Button } from './button';
import { Card, CardContent, CardHeader, CardTitle } from './card';
import { Input } from './input';
import { Text } from './text';

const meta: Meta = {
  title: 'UI/Theme',
};
export default meta;

export const Preview = {
  name: 'Amber',
  render: () => (
    <ScrollView
      style={{ flex: 1, backgroundColor: dark.background }}
      contentContainerStyle={{ padding: 16, gap: 12 }}
    >
      <View>
        <Text style={{ fontWeight: '700', fontSize: 11, letterSpacing: 1, textTransform: 'uppercase', opacity: 0.4, marginBottom: 12 }}>
          Amber
        </Text>
        <View style={{ gap: 8, marginBottom: 12 }}>
          <Button variant="default">Create Job</Button>
          <Button variant="ghost">Cancel</Button>
          <Button variant="destructive">Delete Job</Button>
        </View>
        <View style={{ marginBottom: 12 }}>
          <Input label="Insured Name" placeholder="John Smith" />
        </View>
        <View style={{ gap: 8 }}>
          <Card selected>
            <CardHeader>
              <CardTitle>Living Room</CardTitle>
            </CardHeader>
            <CardContent>
              <Text className="text-hint text-footnote">3 items selected</Text>
            </CardContent>
          </Card>
          <Card accent>
            <CardHeader>
              <CardTitle>Kitchen</CardTitle>
            </CardHeader>
            <CardContent>
              <Text className="text-muted-foreground text-footnote">Accent bar</Text>
            </CardContent>
          </Card>
          <Card selected>
            <CardHeader>
              <CardTitle>Bedroom</CardTitle>
            </CardHeader>
            <CardContent>
              <Text className="text-hint text-footnote">Selected state</Text>
            </CardContent>
          </Card>
        </View>
      </View>
    </ScrollView>
  ),
};
