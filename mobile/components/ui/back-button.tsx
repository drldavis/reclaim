import { useRouter } from 'expo-router';
import { Ionicons } from '@expo/vector-icons';
import { HeaderBackButton } from '@react-navigation/elements';
import { useTheme } from '../../lib/theme-context';

const backButtonStyle = { minHeight: 44 };

function renderBackIcon({ tintColor }: { tintColor: string }) {
  return <Ionicons name="chevron-back" size={24} color={tintColor} />;
}

type Props = {
  fallbackHref: string;
  label?: string;
};

export function BackButton({ fallbackHref, label }: Props) {
  const router = useRouter();
  const colors = useTheme();
  return (
    <HeaderBackButton
      backImage={renderBackIcon}
      label={label}
      tintColor={colors.primary}
      onPress={() =>
        router.canGoBack() ? router.back() : router.replace(fallbackHref)
      }
      style={backButtonStyle}
    />
  );
}
