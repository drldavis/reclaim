import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { ActivityIndicator, FlatList, View } from 'react-native';
import { useJobDetail } from '../../../../lib/hooks/useJobDetail';
import { useJobLineItemSummary } from '../../../../lib/hooks/useJobLineItemSummary';
import { Text, ListItem, FAB, EmptyState, Separator, Badge } from '../../../../components/ui';

export default function JobDetailScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const router = useRouter();
  const { job, isLoading: jobLoading, error } = useJobDetail(id);
  const { itemSelectedByRoom, totalLineItems, isLoading: summaryLoading } = useJobLineItemSummary(id);

  if (jobLoading || summaryLoading) {
    return (
      <View className="flex-1 items-center justify-center bg-background">
        <ActivityIndicator size="large" />
      </View>
    );
  }

  if (error || !job) {
    return (
      <View className="flex-1 items-center justify-center bg-background">
        <Text className="text-base text-muted-foreground">
          {error?.message ?? 'Job not found.'}
        </Text>
      </View>
    );
  }

  return (
    <View className="flex-1 bg-background">
      <Stack.Screen
        options={{
          title: job.insured_name ?? '(No name)',
          headerRight: () => (
            <Text
              onPress={() => router.push(`/jobs/${id}/edit`)}
              className="text-primary font-semibold text-base mx-4"
            >
              Edit
            </Text>
          ),
        }}
      />
      <FlatList
        data={job.rooms}
        keyExtractor={(room) => room.id}
        ListHeaderComponent={
          <>
            <View className="p-4 border-b border-border bg-card">
              <Text className={`text-xl font-bold ${job.insured_name != null ? 'text-foreground' : 'text-muted-foreground italic'}`}>
                {job.insured_name ?? '(No name)'}
              </Text>
              {job.property_address ? (
                <Text className="text-sm text-muted-foreground mt-1">{job.property_address}</Text>
              ) : null}
              {job.date_of_loss ? (
                <Text className="text-xs text-hint mt-0.5">Loss: {job.date_of_loss}</Text>
              ) : null}
              <View className="flex-row gap-2 mt-3">
                <Badge variant="secondary">{job.rooms.length} Room{job.rooms.length !== 1 ? 's' : ''}</Badge>
                <Badge variant="secondary">{totalLineItems} Item{totalLineItems !== 1 ? 's' : ''}</Badge>
              </View>
            </View>
            {job.rooms.length > 0 ? (
              <Text className="text-xs font-semibold text-hint uppercase tracking-widest px-4 py-3">
                Rooms
              </Text>
            ) : null}
          </>
        }
        renderItem={({ item: room }) => {
          const count = itemSelectedByRoom[room.id] ?? 0;
          const subtitle = `${count} item${count !== 1 ? 's' : ''}`;
          return (
            <ListItem
              title={room.name}
              subtitle={subtitle}
              onPress={() => router.push(`/jobs/${id}/rooms/${room.id}`)}
            />
          );
        }}
        ItemSeparatorComponent={() => <Separator />}
        contentContainerStyle={{ flexGrow: 1 }}
        ListEmptyComponent={
          <View className="flex-1 items-center justify-center">
            <EmptyState
              title="No rooms yet"
              subtitle='Tap "+ Add Room" to get started'
            />
          </View>
        }
      />
      <FAB label="Add Room" onPress={() => router.push(`/jobs/${id}/rooms/new`)} />
    </View>
  );
}
