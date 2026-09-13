import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { ActivityIndicator, View } from 'react-native';
import { MoistureReadingsForm } from '../../../../../../../components/MoistureReadingsForm';
import { BackButton, Button, Text } from '../../../../../../../components/ui';
import { useMoistureReadings } from '../../../../../../../lib/hooks/useMoistureReadings';

function routeParam(value: string | string[] | undefined): string {
  return Array.isArray(value) ? (value[0] ?? '') : (value ?? '');
}

export default function NewMoistureReadingsScreen() {
  const params = useLocalSearchParams<{ id: string; roomId: string }>();
  const jobId = routeParam(params.id);
  const roomId = routeParam(params.roomId);
  const router = useRouter();
  const readingsQuery = useMoistureReadings(jobId, roomId);

  if (readingsQuery.isLoading) {
    return (
      <View className="flex-1 items-center justify-center bg-background">
        <ActivityIndicator size="large" />
      </View>
    );
  }

  if (!readingsQuery.data) {
    return (
      <View className="flex-1 items-center justify-center gap-4 bg-background px-8">
        <Stack.Screen
          options={{
            title: 'Add Readings',
            headerLeft: () => (
              <BackButton
                fallbackHref={`/jobs/${jobId}/rooms/${roomId}/moisture-readings`}
                label="Back"
              />
            ),
          }}
        />
        <Text className="text-body text-muted-foreground text-center">
          Moisture readings could not be loaded.
        </Text>
        <Button
          onPress={() => void readingsQuery.refetch()}
          accessibilityLabel="Retry moisture readings"
        >
          Try Again
        </Button>
      </View>
    );
  }

  return (
    <View className="flex-1 bg-background">
      {readingsQuery.error ? (
        <View className="px-4 pt-4 items-start gap-2">
          <Text accessibilityRole="alert" className="text-caption text-destructive">
            Moisture readings may be out of date.
          </Text>
          <Button
            variant="ghost"
            size="sm"
            onPress={() => void readingsQuery.refetch()}
            accessibilityLabel="Retry moisture readings"
          >
            Try Again
          </Button>
        </View>
      ) : null}

      <MoistureReadingsForm
        jobId={jobId}
        roomId={roomId}
        history={readingsQuery.data}
        onSaved={() => router.back()}
      />
    </View>
  );
}
