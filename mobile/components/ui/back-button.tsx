import { useRouter } from 'expo-router';
import { HeaderBackButton } from '@react-navigation/elements';
import { useTheme } from '../../lib/theme-context';

type Props = {
  to: string;
  label?: string;
};

export function BackButton({ to, label }: Props) {
  const router = useRouter();
  const colors = useTheme();
  return (
    <HeaderBackButton
      label={label}
      tintColor={colors.primary}
      onPress={() => (router.canGoBack() ? router.back() : router.replace(to))}
    />
  );
}
