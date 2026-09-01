import { useLocalSearchParams, useRouter } from 'expo-router';
import { HumidityReadingForm } from '../../../../../components/HumidityReadingForm';

export default function NewHumidityReadingScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const router = useRouter();

  return (
    <HumidityReadingForm jobId={id} onSaved={() => router.back()} />
  );
}
