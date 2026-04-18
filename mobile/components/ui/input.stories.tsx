import type { Meta, StoryObj } from '@storybook/react-native';
import { ScrollView, View } from 'react-native';
import { Input } from './input';

const meta: Meta<typeof Input> = {
  title: 'UI/Input',
  component: Input,
  argTypes: {
    label: { control: 'text' },
    error: { control: 'text' },
    placeholder: { control: 'text' },
  },
};

export default meta;
type Story = StoryObj<typeof Input>;

export const Default: Story = {
  args: { placeholder: 'Enter value…' },
};
export const WithLabel: Story = {
  args: { label: 'Insured Name', placeholder: 'John Smith' },
};
export const WithError: Story = {
  args: { label: 'Insured Name', placeholder: 'John Smith', error: 'This field is required' },
};
export const Filled: Story = {
  args: { label: 'Property Address', value: '123 Main St, Anytown, AZ' },
};
export const Disabled: Story = {
  args: { label: 'Insured Name', placeholder: 'John Smith', disabled: true },
};

export const AllVariants: Story = {
  render: () => (
    <ScrollView contentContainerStyle={{ padding: 16, gap: 24 }}>
      <View style={{ gap: 8 }}>
        <Input placeholder="Enter value…" />
      </View>
      <View style={{ gap: 8 }}>
        <Input label="Insured Name" placeholder="John Smith" />
      </View>
      <View style={{ gap: 8 }}>
        <Input label="Insured Name" placeholder="John Smith" error="This field is required" />
      </View>
      <View style={{ gap: 8 }}>
        <Input label="Property Address" value="123 Main St, Anytown, AZ" />
      </View>
      <View style={{ gap: 8 }}>
        <Input label="Insured Name" placeholder="John Smith" disabled />
      </View>
    </ScrollView>
  ),
};
