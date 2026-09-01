import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { ActivityIndicator, ScrollView, View } from 'react-native';
import { BackButton, Button, Text } from '../../../../../components/ui';
import { formatShortDate } from '../../../../../lib/dates';
import { useHumidityReadings } from '../../../../../lib/hooks/useHumidityReadings';
import { HUMIDITY_READING_LOCATIONS } from '../../../../../lib/humidityReadings';

function readingValue(value: number | undefined, suffix = ''): string {
  return value === undefined ? '—' : `${value}${suffix}`;
}

export default function HumidityReadingsOverviewScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const router = useRouter();
  const readingsQuery = useHumidityReadings(id);
  return (
    <View className="flex-1 bg-background">
      <Stack.Screen
        options={{
          title: 'Daily Humidity Readings',
          headerBackTitle: 'Back',
          headerLeft: () => <BackButton fallbackHref={`/jobs/${id}`} label="Job" />,
        }}
      />

      {readingsQuery.isLoading ? (
        <View className="flex-1 items-center justify-center">
          <ActivityIndicator size="large" />
        </View>
      ) : readingsQuery.error || !readingsQuery.data ? (
        <View className="flex-1 items-center justify-center gap-4 px-8">
          <Text className="text-body text-muted-foreground text-center">
            Humidity readings could not be loaded.
          </Text>
          <Button onPress={() => void readingsQuery.refetch()} accessibilityLabel="Retry humidity readings">
            Try Again
          </Button>
        </View>
      ) : (
        <ScrollView contentContainerStyle={{ paddingBottom: 32 }}>
          <View className="px-4 pt-6">
            <Button
              variant="outline"
              size="sm"
              className="self-start mb-5"
              onPress={() => router.push(`/jobs/${id}/humidity-readings/new`)}
              accessibilityLabel="Add Reading"
            >
              + Add Reading
            </Button>
            {readingsQuery.data.entries.length === 0 ? (
              <View className="items-center py-8">
                <Text className="text-body text-muted-foreground">No readings yet.</Text>
              </View>
            ) : (
              <View className="gap-6">
                {readingsQuery.data.entries.map((reading) => (
                  <View key={reading.id}>
                    <View className="flex-row items-center justify-between mb-2">
                      <Text className="text-body font-semibold text-foreground">
                        {formatShortDate(reading.logged_date)}
                      </Text>
                      <Button
                        accessible={false}
                        variant="outline"
                        size="sm"
                        onPress={() => router.push(`/jobs/${id}/humidity-readings/${reading.id}`)}
                      >
                        Edit
                      </Button>
                    </View>
                    <View className="overflow-hidden rounded-xl border border-border bg-card">
                      {HUMIDITY_READING_LOCATIONS.map(({ key: location, label }, index) => {
                        const readingValues = reading.readings[location];
                        return (
                          <View
                            key={location}
                            className={`min-h-12 flex-row items-center px-3 ${
                              index > 0 ? 'border-t border-border' : ''
                            }`}
                          >
                            <Text className="w-[34%] text-caption font-semibold text-foreground">
                              {label}
                            </Text>
                            <Text className="w-[21%] text-micro text-foreground-secondary">
                              RH: {readingValue(readingValues.relative_humidity, '%')}
                            </Text>
                            <Text className="w-[27%] text-micro text-foreground-secondary">
                              Temp: {readingValue(readingValues.temperature)}
                            </Text>
                            <Text className="w-[18%] text-micro text-foreground-secondary">
                              GPP: {readingValue(readingValues.gpp)}
                            </Text>
                          </View>
                        );
                      })}
                    </View>
                  </View>
                ))}
              </View>
            )}
          </View>
        </ScrollView>
      )}
    </View>
  );
}
