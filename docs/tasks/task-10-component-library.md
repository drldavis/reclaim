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

## Step 9 — Usage Pattern in Subsequent Tasks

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

- [ ] `npx expo start` launches without errors after NativeWind config changes
- [ ] A `className` prop on a `<View>` (e.g. `className="flex-1 bg-primary"`) applies the correct color — confirms NativeWind is wired up
- [ ] `<Button>` renders with correct default (blue) and outline styles
- [ ] `<Button loading>` shows an ActivityIndicator instead of text
- [ ] `<Button disabled>` shows at 50% opacity and is not tappable
- [ ] `<Input label="Name" />` renders the label above the field
- [ ] `<Input error="Required" />` renders with a red border and error message below
- [ ] `<Card>` renders with a rounded border
- [ ] `<Badge variant="secondary">` renders with the muted background
- [ ] `@/components/ui` path alias resolves correctly — no TypeScript import errors
- [ ] TypeScript reports no errors on `className` props (`nativewind-env.d.ts` is in place)
