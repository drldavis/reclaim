const { dark } = require('./lib/colors');

/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ['./app/**/*.{ts,tsx}', './components/**/*.{ts,tsx}', './lib/**/*.{ts,tsx}'],
  presets: [require('nativewind/preset')],
  theme: {
    extend: {
      colors: {
        primary: {
          DEFAULT: dark.primary,
          foreground: dark.primaryForeground,
          300: dark.primary300,
          400: dark.primary400,
          600: dark.primary600,
          700: dark.primary700,
          subtle: dark.primarySubtle,
          'subtle-border': dark.primarySubtleBorder,
        },
        background: dark.background,
        foreground: {
          DEFAULT: dark.foreground,
          secondary: dark.foregroundSecondary,
        },
        muted: {
          DEFAULT: dark.muted,
          foreground: dark.mutedForeground,
        },
        border: {
          DEFAULT: dark.border,
          muted: dark.borderMuted,
        },
        hint: dark.foregroundHint,
        destructive: {
          DEFAULT: dark.destructive,
          foreground: dark.destructiveForeground,
          active: dark.destructiveActive,
          border: dark.destructiveBorder,
        },
        card: {
          DEFAULT: dark.card,
          foreground: dark.cardForeground,
          'selected-title': dark.cardSelectedTitle,
        },
        success: dark.success,
        warning: dark.warning,
        info: dark.info,
        violet: dark.violet,
      },
      borderRadius: {
        lg: '8px',
        xl: '10px',
        '2xl': '14px',
      },
      fontFamily: {
        sans: ['System'],
      },
    },
  },
  plugins: [],
};
