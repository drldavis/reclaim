import type { Meta, StoryObj } from '@storybook/react-native';
import { View } from 'react-native';
import { Badge } from './badge';

const meta: Meta<typeof Badge> = {
  title: 'UI/Badge',
  component: Badge,
  argTypes: {
    variant: {
      control: 'select',
      options: ['default', 'secondary', 'destructive', 'success', 'warning', 'info', 'violet'],
    },
  },
};

export default meta;
type Story = StoryObj<typeof Badge>;

export const Default: Story = { args: { children: 'Active', variant: 'default' } };
export const Secondary: Story = { args: { children: 'Archived', variant: 'secondary' } };
export const Destructive: Story = { args: { children: 'Error', variant: 'destructive' } };
export const Success: Story = { args: { children: 'Completed', variant: 'success' } };
export const Warning: Story = { args: { children: 'Warning', variant: 'warning' } };
export const Info: Story = { args: { children: 'Pending', variant: 'info' } };
export const Violet: Story = { args: { children: 'In Review', variant: 'violet' } };

export const AllVariants: Story = {
  render: () => (
    <View className="flex-row gap-2 flex-wrap">
      <Badge variant="default">Active</Badge>
      <Badge variant="success">Completed</Badge>
      <Badge variant="info">Pending</Badge>
      <Badge variant="violet">In Review</Badge>
      <Badge variant="destructive">Error</Badge>
      <Badge variant="secondary">Archived</Badge>
    </View>
  ),
};
