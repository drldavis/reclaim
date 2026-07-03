import { Link, Stack } from 'expo-router';
import { View } from 'react-native';
import { Text } from '../components/ui';

export default function NotFound() {
  return (
    <>
      <Stack.Screen options={{ title: 'Not Found' }} />
      <View className="flex-1 bg-background items-center justify-center px-6">
        <Text className="text-title font-semibold text-foreground mb-4">Page not found</Text>
        <Link href="/" className="text-primary">
          Go home
        </Link>
      </View>
    </>
  );
}
