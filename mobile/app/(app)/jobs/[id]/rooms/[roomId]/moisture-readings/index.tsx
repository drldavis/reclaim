import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { useState } from 'react';
import { ActivityIndicator, ScrollView, View } from 'react-native';
import { MoistureReadingDayCard } from '../../../../../../../components/MoistureReadingDayCard';
import { MoistureReadingEditSheet } from '../../../../../../../components/MoistureReadingEditSheet';
import { BackButton, Button, Text } from '../../../../../../../components/ui';
import { useMoistureReadings } from '../../../../../../../lib/hooks/useMoistureReadings';
import type {
  MoistureReading,
  MoistureReadingDay,
} from '../../../../../../../lib/moistureReadings';

type SelectedReading = {
  day: MoistureReadingDay;
  reading: MoistureReading;
  position: number;
};

function routeParam(value: string | string[] | undefined): string {
  return Array.isArray(value) ? (value[0] ?? '') : (value ?? '');
}

export default function MoistureReadingsScreen() {
  const params = useLocalSearchParams<{ id: string; roomId: string }>();
  const jobId = routeParam(params.id);
  const roomId = routeParam(params.roomId);
  const router = useRouter();
  const readingsQuery = useMoistureReadings(jobId, roomId);
  const [selected, setSelected] = useState<SelectedReading | null>(null);

  return (
    <View className="flex-1 bg-background">
      <Stack.Screen
        options={{
          title: 'Moisture Readings',
          headerLeft: () => (
            <BackButton fallbackHref={`/jobs/${jobId}/rooms/${roomId}`} label="Room" />
          ),
        }}
      />

      {readingsQuery.isLoading && !readingsQuery.data ? (
        <View className="flex-1 items-center justify-center">
          <ActivityIndicator size="large" />
        </View>
      ) : !readingsQuery.data ? (
        <View className="flex-1 items-center justify-center gap-4 px-8">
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
      ) : (
        <ScrollView contentContainerStyle={{ paddingBottom: 32 }}>
          <View className="px-4 pt-6">
            {readingsQuery.error ? (
              <View className="mb-5 items-start gap-2">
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

            <Button
              variant="outline"
              size="sm"
              className="self-start mb-5"
              onPress={() =>
                router.push(`/jobs/${jobId}/rooms/${roomId}/moisture-readings/new`)
              }
              accessibilityLabel="Add moisture readings"
            >
              + Add Readings
            </Button>

            {readingsQuery.data.days.length === 0 ? (
              <View className="items-center py-8">
                <Text className="text-body text-muted-foreground">No readings yet.</Text>
              </View>
            ) : (
              <View className="gap-6">
                {readingsQuery.data.days.map((day) => (
                  <MoistureReadingDayCard
                    key={day.logged_date}
                    day={day}
                    onSelectReading={(reading, position) =>
                      setSelected({ day, reading, position })
                    }
                  />
                ))}
              </View>
            )}
          </View>
        </ScrollView>
      )}

      <MoistureReadingEditSheet
        jobId={jobId}
        roomId={roomId}
        selection={selected}
        onClose={() => setSelected(null)}
      />
    </View>
  );
}
