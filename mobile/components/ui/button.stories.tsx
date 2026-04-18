import type { Meta, StoryObj } from '@storybook/react-native';

import { View } from 'react-native';
import { Button } from './button';
import { Text } from './text';

const meta: Meta<typeof Button> = {
  title: 'UI/Button',
  component: Button,
  argTypes: {
    variant: {
      control: 'select',
      options: ['default', 'outline', 'ghost', 'destructive'],
    },
    size: {
      control: 'select',
      options: ['sm', 'default', 'lg'],
    },
    loading: { control: 'boolean' },
    disabled: { control: 'boolean' },
  },
};

export default meta;
type Story = StoryObj<typeof Button>;

export const Default: Story = { args: { children: 'Create Job', variant: 'default' } };
export const Outline: Story = { args: { children: 'Create Job', variant: 'outline' } };
export const Ghost: Story = { args: { children: 'Cancel', variant: 'ghost' } };
export const Destructive: Story = { args: { children: 'Delete Job', variant: 'destructive' } };
export const DestructiveHover: Story = { args: { children: 'Delete Job', variant: 'destructive', forcedPressed: true } };
export const Loading: Story = { args: { children: 'Creating…', loading: true } };
export const Disabled: Story = { args: { children: 'Create Job', disabled: true } };
export const Small: Story = { args: { children: 'Add Item', size: 'sm' } };
export const Large: Story = { args: { children: 'Create Job', size: 'lg' } };

export const AllVariants: Story = {
  render: () => (
    <View className="gap-3 px-4">
      {(
        [
          ['Default',      <Button variant="default">Create Job</Button>],
          ['Outline',      <Button variant="outline">Create Job</Button>],
          ['Ghost',        <Button variant="ghost">Cancel</Button>],
          ['Destructive',  <Button variant="destructive">Delete Job</Button>],
          ['Destr. hover', <Button variant="destructive" forcedPressed>Delete Job</Button>],
          ['Loading',      <Button loading>Creating…</Button>],
          ['Disabled',     <Button disabled>Create Job</Button>],
        ] as [string, React.ReactNode][]
      ).map(([label, btn]) => (
        <View key={label} className="flex-row items-center gap-3">
          <Text className="text-muted-foreground w-24 text-right text-sm">{label}</Text>
          <View className="flex-1">{btn}</View>
        </View>
      ))}
    </View>
  ),
};
