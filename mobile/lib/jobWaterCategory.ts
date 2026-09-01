export const WATER_CATEGORIES = [
  { value: null, label: 'Not set' },
  { value: 'cat_1', label: 'CAT 1' },
  { value: 'cat_2', label: 'CAT 2' },
  { value: 'cat_3', label: 'CAT 3' },
  { value: 'mold', label: 'MOLD' },
] as const;

export type WaterCategory = Exclude<(typeof WATER_CATEGORIES)[number]['value'], null>;
