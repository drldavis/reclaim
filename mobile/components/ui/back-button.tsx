import { useRouter } from 'expo-router';
import { HeaderBackButton } from '@react-navigation/elements';
import { useTheme } from '../../lib/theme-context';

const backButtonStyle = { minHeight: 44 };

type Props = {
  fallbackHref: string;
  label?: string;
};

export function BackButton({ fallbackHref, label }: Props) {
  const router = useRouter();
  const colors = useTheme();
  return (
    <HeaderBackButton
      label={label}
      tintColor={colors.primary}
      onPress={() =>
        router.canGoBack() ? router.back() : router.replace(fallbackHref)
      }
      style={backButtonStyle}
    />
  );
}
