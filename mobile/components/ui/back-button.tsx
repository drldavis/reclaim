import { Ionicons } from '@expo/vector-icons';
import { useRouter } from 'expo-router';
import { HeaderBackButton } from '@react-navigation/elements';
import { useTheme } from '../../lib/theme-context';

type Props = {
  fallbackHref: string;
  label?: string;
};

function renderBackIcon({ tintColor }: { tintColor: string }) {
  return <Ionicons name="chevron-back" size={28} color={tintColor} />;
}

export function BackButton({ fallbackHref, label }: Props) {
  const router = useRouter();
  const colors = useTheme();

  return (
    <HeaderBackButton
      backImage={renderBackIcon}
      label={label}
      tintColor={colors.primary}
      accessibilityLabel={label}
      onPress={() =>
        router.canGoBack() ? router.back() : router.replace(fallbackHref)
      }
    />
  );
}
