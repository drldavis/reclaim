import { useLocalSearchParams, useRouter } from 'expo-router';
import { ActivityIndicator, View } from 'react-native';
import { HumidityReadingForm } from '../../../../../components/HumidityReadingForm';
import { Button, Text } from '../../../../../components/ui';
import { useHumidityReadings } from '../../../../../lib/hooks/useHumidityReadings';

export default function EditHumidityReadingScreen() {
  const { id, readingId } = useLocalSearchParams<{ id: string; readingId: string }>();
  const router = useRouter();
  const readingsQuery = useHumidityReadings(id);
  const reading = readingsQuery.data?.entries.find((item) => item.id === readingId);

  if (readingsQuery.isLoading) {
    return (
      <View className="flex-1 items-center justify-center">
        <ActivityIndicator size="large" />
      </View>
    );
  }

  if (!reading) {
    return (
      <View className="flex-1 items-center justify-center gap-4 px-8">
        <Text className="text-body text-muted-foreground text-center">
          The reading could not be found.
        </Text>
        <Button onPress={() => void readingsQuery.refetch()} accessibilityLabel="Retry reading">
          Try Again
        </Button>
      </View>
    );
  }

  return (
    <HumidityReadingForm jobId={id} reading={reading} onSaved={() => router.back()} />
  );
}
