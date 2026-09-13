import { useAuth } from '@clerk/clerk-expo';
import { Redirect, Stack } from 'expo-router';
import { useTheme } from '../../lib/theme-context';

export default function AppLayout() {
  const colors = useTheme();
  const { isSignedIn } = useAuth();

  if (!isSignedIn) {
    return <Redirect href="/(auth)/sign-in" />;
  }

  return (
    <Stack screenOptions={{ headerShadowVisible: false, headerTintColor: colors.primary }}>
      <Stack.Screen name="index" options={{ title: 'Jobs', headerBackVisible: false }} />
      <Stack.Screen name="jobs/new" options={{ title: 'New Job' }} />
      <Stack.Screen name="jobs/[id]/index" options={{ title: '' }} />
      <Stack.Screen name="jobs/[id]/edit" options={{ title: 'Edit Job' }} />
      <Stack.Screen name="jobs/[id]/rooms/new" options={{ title: 'Add Room' }} />
      <Stack.Screen name="jobs/[id]/rooms/[roomId]/index" options={{ title: '' }} />
      <Stack.Screen name="jobs/[id]/rooms/[roomId]/moisture-readings/index" options={{ title: 'Moisture Readings' }} />
      <Stack.Screen name="jobs/[id]/rooms/[roomId]/moisture-readings/new" options={{ title: 'Add Readings' }} />
      <Stack.Screen name="jobs/[id]/humidity-readings/index" options={{ title: 'Daily Humidity Readings' }} />
      <Stack.Screen name="jobs/[id]/humidity-readings/new" options={{ title: 'New Reading' }} />
      <Stack.Screen name="jobs/[id]/humidity-readings/[readingId]" options={{ title: '' }} />
      <Stack.Screen name="settings" options={{ title: 'Settings' }} />
    </Stack>
  );
}
