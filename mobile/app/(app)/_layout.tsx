import { Stack } from 'expo-router';

export default function AppLayout() {
  return (
    <Stack screenOptions={{ headerShadowVisible: false }}>
      <Stack.Screen name="index" options={{ title: 'Jobs', headerBackVisible: false }} />
      <Stack.Screen name="jobs/new" options={{ title: 'New Job' }} />
      <Stack.Screen name="jobs/[id]/index" options={{ title: '', headerBackTitle: 'Jobs' }} />
      <Stack.Screen name="jobs/[id]/edit" options={{ title: 'Edit Job' }} />
      <Stack.Screen name="jobs/[id]/rooms/new" options={{ title: 'Add Room' }} />
      <Stack.Screen name="jobs/[id]/rooms/[roomId]" options={{ title: '', headerBackTitle: 'Job' }} />
      <Stack.Screen name="settings" options={{ title: 'Settings' }} />
    </Stack>
  );
}
