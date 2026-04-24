export type Colors = typeof dark;

export const dark = {
  // Brand
  primary300: '#FCD34D',
  primary400: '#FBBF24',
  primary: '#F5930B',
  primaryForeground: '#1C0A00',
  primary600: '#D97706',
  primary700: '#B45309',
  primarySubtle: 'rgba(245, 147, 11, 0.07)',
  primarySubtleBorder: 'rgba(245, 147, 11, 0.18)',

  // Backgrounds & surfaces
  background: '#0A0F1E',
  card: '#111827',
  cardForeground: '#F9FAFB',
  muted: '#1F2937',
  mutedForeground: '#B0B7C3',

  // Borders
  border: '#374151',
  borderMuted: '#1F2937',

  // Text
  foreground: '#F9FAFB',
  foregroundSecondary: '#D1D5DB',
  foregroundHint: '#6B7280',

  // Semantic
  success: '#34D399',
  warning: '#FDE68A',
  destructive: '#F87171',
  destructiveForeground: '#FFFFFF',
  destructiveActive: '#EF4444',
  destructiveBorder: 'rgba(248, 113, 113, 0.3)',
  info: '#60A5FA',
  violet: '#A78BFA',

  // Card states
  cardSelectedTitle: '#E5E7EB',

  // Neutral scale
  neutral50:  '#0A0F1E',  // = background
  neutral100: '#0F172A',
  neutral200: '#111827',  // = card
  neutral300: '#1F2937',  // = muted
  neutral400: '#374151',  // = border
  neutral500: '#4B5563',
  neutral600: '#6B7280',  // = foregroundHint
  neutral700: '#B0B7C3',  // = mutedForeground
  neutral800: '#D1D5DB',  // = foregroundSecondary
  neutral900: '#F9FAFB',  // = foreground
};

// Placeholder until light mode values are defined
export const light = dark;
