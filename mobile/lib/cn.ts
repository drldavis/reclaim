import { clsx, type ClassValue } from 'clsx';
import { extendTailwindMerge } from 'tailwind-merge';

// Extend tailwind-merge so it knows our custom Tailwind tokens are in the same
// conflict groups as the standard utilities. Without this, twMerge treats
// e.g. `text-foreground` and `text-primary` as non-conflicting unknown classes
// and keeps both — whichever NativeWind applies last wins, which is wrong.
const twMerge = extendTailwindMerge({
  extend: {
    classGroups: {
      'text-color': [
        {
          text: [
            'foreground',
            'primary',
            'muted-foreground',
            'hint',
            'card-foreground',
            'destructive',
            'success',
            'warning',
            'info',
            'violet',
            'primary-foreground',
            'foreground-secondary',
          ],
        },
      ],
      'font-size': [
        { text: ['display', 'title', 'subhead', 'body', 'callout', 'footnote', 'caption', 'micro'] },
      ],
      'bg-color': [
        {
          bg: [
            'background',
            'card',
            'muted',
            'primary',
            'primary-subtle',
            'destructive',
            'success',
          ],
        },
      ],
      'border-color': [
        {
          border: [
            'border',
            'border-muted',
            'primary',
            'primary-subtle-border',
            'destructive',
            'destructive-border',
          ],
        },
      ],
    },
  },
});

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}
