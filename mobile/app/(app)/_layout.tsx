import { Stack } from 'expo-router';
import { useTheme } from '../../lib/theme-context';

export default function AppLayout() {
  const colors = useTheme();
  return (
    <Stack screenOptions={{ headerShadowVisible: false, headerTintColor: colors.primary }}>
      <Stack.Screen name="index" options={{ title: 'Jobs', headerBackVisible: false }} />
      <Stack.Screen name="jobs/new" options={{ title: 'New Job', headerBackTitle: 'Jobs' }} />
      <Stack.Screen name="jobs/[id]/index" options={{ title: '', headerBackTitle: 'Jobs' }} />
      <Stack.Screen
        name="jobs/[id]/edit"
        options={{ title: 'Edit Job', headerBackTitle: 'Job' }}
      />
      <Stack.Screen name="jobs/[id]/rooms/new" options={{ title: 'Add Room' }} />
      <Stack.Screen name="jobs/[id]/rooms/[roomId]" options={{ title: '', headerBackTitle: 'Job' }} />
      <Stack.Screen name="settings" options={{ title: 'Settings' }} />
    </Stack>
  );
}
