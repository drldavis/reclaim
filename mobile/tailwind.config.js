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
        neutral: {
          50:  dark.neutral50,
          100: dark.neutral100,
          200: dark.neutral200,
          300: dark.neutral300,
          400: dark.neutral400,
          500: dark.neutral500,
          600: dark.neutral600,
          700: dark.neutral700,
          800: dark.neutral800,
          900: dark.neutral900,
        },
      },
      fontSize: {
        display: '28px',
        h1: '22px',
        h2: '18px',
        h3: '16px',
        base: '17px',
        sm: '15px',
        small: '14px',
        micro: '12px',
        mono: '15px',
      },
      lineHeight: {
        tight: '1.2',
        snug: '1.35',
      },
      letterSpacing: {
        tight: '-0.02em',
        wide: '0.04em',
        wider: '0.08em',
      },
      borderRadius: {
        lg: '8px',
        xl: '10px',
        '2xl': '12px',
        '3xl': '16px',
        fab: '50%',
      },
      fontFamily: {
        sans: ['System'],
      },
    },
  },
  plugins: [],
};
