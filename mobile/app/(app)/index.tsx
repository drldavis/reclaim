import { ActivityIndicator, Alert, FlatList, View } from 'react-native';
import { Stack, useRouter } from 'expo-router';
import { useJobsList } from '../../lib/hooks/useJobsList';
import { useDeleteJob } from '../../lib/hooks/useDeleteJob';
import { Text, FAB, EmptyState, Separator } from '../../components/ui';
import { SwipeableJobRow } from '../../components/SwipeableJobRow';

export default function JobsListScreen() {
  const router = useRouter();
  const { jobs, isLoading, error, fetchNextPage, hasNextPage, isFetchingNextPage } = useJobsList();
  const { mutate: deleteJob } = useDeleteJob();

  function handleDeleteJob(jobId: string, jobName: string) {
    Alert.alert(
      'Delete Job',
      `Are you sure you want to delete "${jobName}"? This cannot be undone.`,
      [
        { text: 'Cancel', style: 'cancel' },
        {
          text: 'Delete',
          style: 'destructive',
          onPress: () => deleteJob(jobId),
        },
      ],
    );
  }

  if (isLoading) {
    return (
      <View className="flex-1 bg-background items-center justify-center">
        <ActivityIndicator />
      </View>
    );
  }

  if (error) {
    return (
      <View className="flex-1 bg-background items-center justify-center">
        <Text className="text-destructive text-center p-6">{error.message}</Text>
      </View>
    );
  }

  return (
    <View className="flex-1 bg-background">
      <Stack.Screen options={{ title: 'Jobs' }} />
      <FlatList
        data={jobs}
        keyExtractor={(item) => item.id}
        renderItem={({ item }) => (
          <SwipeableJobRow
            title={
              item.insured_name != null ? (
                item.insured_name
              ) : (
                <Text className="text-base font-medium text-muted-foreground italic">(No name)</Text>
              )
            }
            subtitle={item.property_address ?? undefined}
            trailing={
              item.date_of_loss != null ? (
                <Text className="text-sm text-muted-foreground">{item.date_of_loss}</Text>
              ) : undefined
            }
            onPress={() => router.push(`/jobs/${item.id}`)}
            onDeletePress={() =>
              handleDeleteJob(item.id, item.insured_name ?? '(No name)')
            }
          />
        )}
        ItemSeparatorComponent={() => <Separator />}
        contentContainerStyle={{ flexGrow: 1 }}
        ListEmptyComponent={
          <View className="flex-1 items-center justify-center">
            <EmptyState title="No jobs yet" subtitle="Tap + to create your first job" />
          </View>
        }
        ListFooterComponent={
          isFetchingNextPage ? <ActivityIndicator className="py-4" /> : null
        }
        onEndReached={() => {
          if (hasNextPage && !isFetchingNextPage) {
            void fetchNextPage();
          }
        }}
        onEndReachedThreshold={0.3}
      />
      <FAB onPress={() => router.push('/jobs/new')} />
    </View>
  );
}
