import { Stack } from 'expo-router';
import { useTheme } from '../../lib/theme-context';

export default function AppLayout() {
  const colors = useTheme();

  return (
    <Stack
      screenOptions={{
        headerStyle: { backgroundColor: colors.background },
        headerTintColor: colors.foreground,
        headerTitleStyle: { color: colors.foreground },
      }}
    >
      <Stack.Screen name="index" options={{ title: 'Jobs' }} />
      <Stack.Screen name="jobs/new" options={{ title: 'New Job' }} />
      <Stack.Screen name="jobs/[id]/index" options={{ title: '' }} />
      <Stack.Screen name="jobs/[id]/edit" options={{ title: 'Edit Job' }} />
      <Stack.Screen name="jobs/[id]/rooms/new" options={{ title: 'Add Room' }} />
      <Stack.Screen name="jobs/[id]/rooms/[roomId]" options={{ title: 'Room' }} />
    </Stack>
  );
}
