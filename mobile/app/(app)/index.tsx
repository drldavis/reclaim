import { useAuth } from '@clerk/clerk-expo';
import { useQuery } from '@tanstack/react-query';
import { useEffect } from 'react';
import { Text, View } from 'react-native';
import { useApiClient } from '../../lib/api';

export default function JobsListScreen() {
  const api = useApiClient();
  const { getToken } = useAuth();

  useEffect(() => {
    getToken().then(t => console.log('TOKEN:', t));
  }, []);

  const { data, isLoading, error } = useQuery({
    queryKey: ['health'],
    queryFn: () => api.get<{ status: string }>('/health'),
  });

  return (
    <View style={{ flex: 1, alignItems: 'center', justifyContent: 'center' }}>
      <Text>Screen: (app)/index — Jobs List</Text>
      {isLoading && <Text>Checking API…</Text>}
      {error && <Text>API error: {String(error)}</Text>}
      {data && <Text>API status: {data.status}</Text>}
    </View>
  );
}
