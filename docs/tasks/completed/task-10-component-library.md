# Plan: Task 10 — Component Library (NativeWind + react-native-reusables)

## Context
Task 9 scaffolded the mobile app with placeholder screens using React Native's built-in `StyleSheet`. Before building out the real screens (tasks 11–16), this task establishes a shared component library so every screen is built on a consistent design foundation.

The approach mirrors shadcn/ui but for React Native:
- **NativeWind** provides Tailwind CSS utility classes in React Native (`className="flex-1 bg-white p-4"`).
- **react-native-reusables** provides copy-paste primitives (Button, Input, Card, Text, etc.) styled with NativeWind — the same philosophy as shadcn (you own the source, no runtime dependency lock-in).

The goal is a set of base components in `mobile/components/ui/` that every subsequent screen imports, plus a global color/typography config that makes the whole app feel cohesive.

---

## Step 1 — Install NativeWind

NativeWind v4 targets Expo SDK 50+. Install with `npx expo install` to get the SDK-matched version:

```bash
cd mobile
npx expo install nativewind tailwindcss react-native-reanimated react-native-safe-area-context
```

Initialize Tailwind:

```bash
npx tailwindcss init
```

This creates `tailwind.config.js` at the root of `mobile/`.

---

## Step 2 — Configure Tailwind (`tailwind.config.js`)

```js
/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ['./app/**/*.{ts,tsx}', './components/**/*.{ts,tsx}', './lib/**/*.{ts,tsx}'],
  presets: [require('nativewind/preset')],
  theme: {
    extend: {
      colors: {
        // Brand
        primary: {
          DEFAULT: '#2563EB',   // blue-600
          foreground: '#FFFFFF',
        },
        // Semantic
        background: '#FFFFFF',
        foreground: '#111827',  // gray-900
        muted: {
          DEFAULT: '#F9FAFB',   // gray-50
          foreground: '#6B7280', // gray-500
        },
        border: '#E5E7EB',      // gray-200
        destructive: {
          DEFAULT: '#DC2626',   // red-600
          foreground: '#FFFFFF',
        },
        card: {
          DEFAULT: '#FFFFFF',
          foreground: '#111827',
        },
      },
      fontFamily: {
        sans: ['System'],
      },
    },
  },
  plugins: [],
};
```

---

## Step 3 — Configure Babel (`babel.config.js`)

Add the NativeWind Babel preset to `mobile/babel.config.js`:

```js
module.exports = function (api) {
  api.cache(true);
  return {
    presets: [
      ['babel-preset-expo', { jsxImportSource: 'nativewind' }],
      'nativewind/babel',
    ],
  };
};
```

---

## Step 4 — Configure Metro (`metro.config.js`)

Create `mobile/metro.config.js` if it doesn't exist:

```js
const { getDefaultConfig } = require('expo/metro-config');
const { withNativeWind } = require('nativewind/metro');

const config = getDefaultConfig(__dirname);

module.exports = withNativeWind(config, { input: './global.css' });
```

---

## Step 5 — Global CSS (`global.css`)

Create `mobile/global.css`:

```css
@tailwind base;
@tailwind components;
@tailwind utilities;
```

---

## Step 6 — Import Global CSS in Root Layout

Update `mobile/app/_layout.tsx` to import the global CSS at the top:

```tsx
import '../global.css';
// ... rest of existing layout
```

---

## Step 7 — TypeScript Types for `className`

Create `mobile/nativewind-env.d.ts`:

```ts
/// <reference types="nativewind/types" />
```

This gives TypeScript the `className` prop on all React Native core components.

---

## Step 8 — Component Library (`components/ui/`)

Create each component as a file in `mobile/components/ui/`. These are adapted from react-native-reusables primitives — copy the source directly so the project owns them.

### `components/ui/text.tsx`

```tsx
import { Text as RNText, TextProps } from 'react-native';

export function Text({ className, ...props }: TextProps) {
  return <RNText className={`text-foreground font-sans ${className ?? ''}`} {...props} />;
}
```

### `components/ui/button.tsx`

```tsx
import { ActivityIndicator, TouchableOpacity, TouchableOpacityProps } from 'react-native';
import { Text } from './text';

type ButtonVariant = 'default' | 'outline' | 'ghost' | 'destructive';
type ButtonSize = 'default' | 'sm' | 'lg';

type ButtonProps = TouchableOpacityProps & {
  variant?: ButtonVariant;
  size?: ButtonSize;
  loading?: boolean;
  children: React.ReactNode;
};

const variantClasses: Record<ButtonVariant, { container: string; text: string }> = {
  default:     { container: 'bg-primary',              text: 'text-primary-foreground font-semibold' },
  outline:     { container: 'border border-border bg-background', text: 'text-foreground font-semibold' },
  ghost:       { container: '',                         text: 'text-foreground' },
  destructive: { container: 'bg-destructive',           text: 'text-destructive-foreground font-semibold' },
};

const sizeClasses: Record<ButtonSize, { container: string; text: string }> = {
  sm:      { container: 'px-3 py-2 rounded-lg',    text: 'text-sm' },
  default: { container: 'px-4 py-3 rounded-xl',    text: 'text-base' },
  lg:      { container: 'px-6 py-4 rounded-xl',    text: 'text-lg' },
};

export function Button({
  variant = 'default',
  size = 'default',
  loading = false,
  disabled,
  className,
  children,
  ...props
}: ButtonProps) {
  const { container, text } = variantClasses[variant];
  const { container: sizeContainer, text: sizeText } = sizeClasses[size];
  const isDisabled = disabled || loading;

  return (
    <TouchableOpacity
      className={`items-center justify-center ${container} ${sizeContainer} ${isDisabled ? 'opacity-50' : ''} ${className ?? ''}`}
      disabled={isDisabled}
      activeOpacity={0.8}
      {...props}
    >
      {loading ? (
        <ActivityIndicator color={variant === 'outline' || variant === 'ghost' ? '#111827' : '#fff'} />
      ) : (
        <Text className={`${text} ${sizeText}`}>{children}</Text>
      )}
    </TouchableOpacity>
  );
}
```

### `components/ui/input.tsx`

```tsx
import { TextInput, TextInputProps, View } from 'react-native';
import { Text } from './text';

type InputProps = TextInputProps & {
  label?: string;
  error?: string;
};

export function Input({ label, error, className, ...props }: InputProps) {
  return (
    <View className="gap-1">
      {label ? (
        <Text className="text-sm text-muted-foreground">{label}</Text>
      ) : null}
      <TextInput
        className={`border rounded-xl px-3 py-3 text-base text-foreground bg-muted ${
          error ? 'border-destructive' : 'border-border'
        } ${className ?? ''}`}
        placeholderTextColor="#9CA3AF"
        {...props}
      />
      {error ? (
        <Text className="text-sm text-destructive">{error}</Text>
      ) : null}
    </View>
  );
}
```

### `components/ui/card.tsx`

```tsx
import { View, ViewProps } from 'react-native';
import { Text } from './text';

export function Card({ className, children, ...props }: ViewProps) {
  return (
    <View
      className={`bg-card rounded-2xl border border-border p-4 ${className ?? ''}`}
      {...props}
    >
      {children}
    </View>
  );
}

export function CardHeader({ className, children, ...props }: ViewProps) {
  return (
    <View className={`mb-3 ${className ?? ''}`} {...props}>
      {children}
    </View>
  );
}

export function CardTitle({ children, className }: { children: React.ReactNode; className?: string }) {
  return <Text className={`text-lg font-semibold text-foreground ${className ?? ''}`}>{children}</Text>;
}

export function CardContent({ className, children, ...props }: ViewProps) {
  return (
    <View className={className} {...props}>
      {children}
    </View>
  );
}
```

### `components/ui/separator.tsx`

```tsx
import { View } from 'react-native';

export function Separator({ className }: { className?: string }) {
  return <View className={`h-px bg-border ${className ?? ''}`} />;
}
```

### `components/ui/badge.tsx`

```tsx
import { View } from 'react-native';
import { Text } from './text';

type BadgeVariant = 'default' | 'secondary' | 'destructive' | 'outline';

const variantClasses: Record<BadgeVariant, { container: string; text: string }> = {
  default:     { container: 'bg-primary',           text: 'text-primary-foreground' },
  secondary:   { container: 'bg-muted',              text: 'text-muted-foreground' },
  destructive: { container: 'bg-destructive',        text: 'text-destructive-foreground' },
  outline:     { container: 'border border-border',  text: 'text-foreground' },
};

export function Badge({
  children,
  variant = 'default',
  className,
}: {
  children: React.ReactNode;
  variant?: BadgeVariant;
  className?: string;
}) {
  const { container, text } = variantClasses[variant];
  return (
    <View className={`rounded-full px-2 py-0.5 self-start ${container} ${className ?? ''}`}>
      <Text className={`text-xs font-semibold ${text}`}>{children}</Text>
    </View>
  );
}
```

### `components/ui/index.ts`

Barrel export for clean imports:

```ts
export { Badge } from './badge';
export { Button } from './button';
export { Card, CardContent, CardHeader, CardTitle } from './card';
export { Input } from './input';
export { Separator } from './separator';
export { Text } from './text';
```

---

## Step 9 — Storybook Setup

### Install

```bash
cd mobile
npx storybook@latest init --type react_native
```

The init wizard installs `@storybook/react-native`, `@storybook/addon-ondevice-controls`, `@storybook/addon-ondevice-actions`, and creates a `.storybook/` config directory.

### Entry Point Toggle

Storybook replaces the app entry point when `STORYBOOK_ENABLED=true`. Update `mobile/package.json`:

```json
{
  "main": "expo-router/entry"
}
```

Create `mobile/index.js` as a conditional entry:

```js
import { registerRootComponent } from 'expo';
import { ExpoRoot } from 'expo-router';

// Toggle via STORYBOOK_ENABLED env var.
// Run with: STORYBOOK_ENABLED=true npx expo start
const isStorybookEnabled = process.env.STORYBOOK_ENABLED === 'true';

async function main() {
  if (isStorybookEnabled) {
    const StorybookUI = (await import('./.storybook')).default;
    registerRootComponent(StorybookUI);
  } else {
    registerRootComponent(ExpoRoot);
  }
}

main();
```

Update `package.json` main field:

```json
{
  "main": "index.js"
}
```

Add a convenience script to `package.json`:

```json
{
  "scripts": {
    "storybook": "STORYBOOK_ENABLED=true expo start"
  }
}
```

### `.storybook/main.ts`

```ts
import type { StorybookConfig } from '@storybook/react-native';

const main: StorybookConfig = {
  stories: ['../components/**/*.stories.?(ts|tsx)'],
  addons: [
    '@storybook/addon-ondevice-controls',
    '@storybook/addon-ondevice-actions',
  ],
};

export default main;
```

### `.storybook/preview.tsx`

```tsx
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
```

The decorator wraps every story in a padded white container — consistent with how components will appear in the real app.

---

## Step 10 — Stories

Create a story file alongside each component in `components/ui/`.

### `components/ui/button.stories.tsx`

```tsx
import type { Meta, StoryObj } from '@storybook/react-native';
import { View } from 'react-native';
import { Button } from './button';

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
export const Outline: Story = { args: { children: 'Cancel', variant: 'outline' } };
export const Ghost: Story = { args: { children: 'Skip', variant: 'ghost' } };
export const Destructive: Story = { args: { children: 'Delete Job', variant: 'destructive' } };
export const Loading: Story = { args: { children: 'Saving…', loading: true } };
export const Disabled: Story = { args: { children: 'Unavailable', disabled: true } };
export const Small: Story = { args: { children: 'Add Item', size: 'sm' } };
export const Large: Story = { args: { children: 'Create Job', size: 'lg' } };

// Show all variants side by side
export const AllVariants: Story = {
  render: () => (
    <View className="gap-3">
      <Button variant="default">Default</Button>
      <Button variant="outline">Outline</Button>
      <Button variant="ghost">Ghost</Button>
      <Button variant="destructive">Destructive</Button>
      <Button loading>Loading</Button>
      <Button disabled>Disabled</Button>
    </View>
  ),
};
```

### `components/ui/input.stories.tsx`

```tsx
import type { Meta, StoryObj } from '@storybook/react-native';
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
```

### `components/ui/card.stories.tsx`

```tsx
import type { Meta, StoryObj } from '@storybook/react-native';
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

export const Plain: StoryObj = {
  render: () => (
    <Card>
      <Text>Simple card with no header.</Text>
    </Card>
  ),
};
```

### `components/ui/badge.stories.tsx`

```tsx
import type { Meta, StoryObj } from '@storybook/react-native';
import { View } from 'react-native';
import { Badge } from './badge';

const meta: Meta<typeof Badge> = {
  title: 'UI/Badge',
  component: Badge,
  argTypes: {
    variant: {
      control: 'select',
      options: ['default', 'secondary', 'destructive', 'outline'],
    },
  },
};

export default meta;
type Story = StoryObj<typeof Badge>;

export const Default: Story = { args: { children: 'Active', variant: 'default' } };
export const Secondary: Story = { args: { children: 'Archived', variant: 'secondary' } };
export const Destructive: Story = { args: { children: 'Error', variant: 'destructive' } };
export const Outline: Story = { args: { children: 'Job', variant: 'outline' } };

export const AllVariants: Story = {
  render: () => (
    <View className="flex-row gap-2 flex-wrap">
      <Badge variant="default">Active</Badge>
      <Badge variant="secondary">Archived</Badge>
      <Badge variant="destructive">Error</Badge>
      <Badge variant="outline">Job</Badge>
    </View>
  ),
};
```

### `components/ui/text.stories.tsx`

```tsx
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
```

### `components/ui/separator.stories.tsx`

```tsx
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
```

---

## Step 12 — Usage Pattern in Subsequent Tasks

All screens (tasks 11–16) import from `@/components/ui` using the path alias. Add the alias to `tsconfig.json`:

```json
{
  "extends": "expo/tsconfig.base",
  "compilerOptions": {
    "strict": true,
    "paths": {
      "@/*": ["./*"]
    }
  }
}
```

And in `babel.config.js`, add the module resolver:

```bash
npm install --save-dev babel-plugin-module-resolver
```

```js
// babel.config.js
module.exports = function (api) {
  api.cache(true);
  return {
    presets: [
      ['babel-preset-expo', { jsxImportSource: 'nativewind' }],
      'nativewind/babel',
    ],
    plugins: [
      ['module-resolver', {
        root: ['./'],
        alias: { '@': './' },
      }],
    ],
  };
};
```

Usage in any screen:

```tsx
import { Button, Card, Input, Text } from '@/components/ui';
```

---

## Verification

**NativeWind**
- [ ] `npx expo start` launches without errors after NativeWind config changes
- [ ] A `className` prop on a `<View>` (e.g. `className="flex-1 bg-primary"`) applies the correct color — confirms NativeWind is wired up
- [ ] TypeScript reports no errors on `className` props (`nativewind-env.d.ts` is in place)
- [ ] `@/components/ui` path alias resolves correctly — no TypeScript import errors

**Components**
- [ ] `<Button>` renders with correct default (blue) and outline styles
- [ ] `<Button loading>` shows an ActivityIndicator instead of text
- [ ] `<Button disabled>` shows at 50% opacity and is not tappable
- [ ] `<Input label="Name" />` renders the label above the field
- [ ] `<Input error="Required" />` renders with a red border and error message below
- [ ] `<Card>` renders with a rounded border
- [ ] `<Badge variant="secondary">` renders with the muted background

**Storybook**
- [ ] `npm run storybook` launches the Expo app in Storybook mode
- [ ] The Storybook navigator sidebar lists all 6 component groups (Button, Input, Card, Badge, Text, Separator)
- [ ] Button — all 6 variants render correctly; the Controls panel knobs (variant, size, loading, disabled) update the component live
- [ ] Input — WithLabel story shows label above field; WithError story shows red border and message below
- [ ] Card — Default story renders a card with header and content
- [ ] Badge — AllVariants story shows all 4 variants
- [ ] Text — Scale story shows the full type scale
- [ ] Separator — Default story renders a hairline between two text elements
- [ ] `npx expo start` (without `STORYBOOK_ENABLED`) runs the normal app, not Storybook
