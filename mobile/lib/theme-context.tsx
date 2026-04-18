import { useColorScheme } from 'nativewind';
import { dark, light, type Colors } from './colors';

export function useTheme(): Colors {
  const { colorScheme } = useColorScheme();
  return colorScheme === 'dark' ? dark : light;
}
