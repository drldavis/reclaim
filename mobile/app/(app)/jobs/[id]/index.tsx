import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { ActivityIndicator, ScrollView, TouchableOpacity, View } from 'react-native';
import { useJobDetail } from '../../../../lib/hooks/useJobDetail';
import { useJobLineItemSummary } from '../../../../lib/hooks/useJobLineItemSummary';
import { Badge, Button, Separator, Text } from '../../../../components/ui';

export default function JobDetailScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const router = useRouter();
  const { job, isLoading: jobLoading, error } = useJobDetail(id);
  const { itemSelectedByRoom, jobLevelItems, isLoading: summaryLoading } = useJobLineItemSummary(id);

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

  const roomCount = job.rooms.length;

  return (
    <View className="flex-1 bg-background">
      <Stack.Screen
        options={{
          title: job.insured_name ?? '(No name)',
          headerRight: () => (
            <Text
              onPress={() => router.push(`/jobs/${id}/edit`)}
              className="text-primary font-semibold text-base mr-4"
            >
              Edit
            </Text>
          ),
        }}
      />
      <ScrollView contentContainerStyle={{ paddingBottom: 40 }}>
        {/* Header */}
        <View className="px-4 pt-5 pb-4">
          <Text className="text-3xl font-bold text-foreground mb-3">
            {job.insured_name ?? '(No name)'}
          </Text>
          <View className="flex-row items-center justify-between">
            <Badge variant="secondary">
              {`• ${roomCount} Room${roomCount !== 1 ? 's' : ''}`}
            </Badge>
            <Badge variant="secondary">{job.status}</Badge>
          </View>
        </View>

        {/* ROOMS section */}
        <View className="px-4 mb-4">
          <Text className="text-xs font-semibold text-hint uppercase tracking-widest mb-2">
            Rooms
          </Text>
          <View className="bg-card rounded-2xl border border-border overflow-hidden">
            {job.rooms.map((room, index) => {
              const count = itemSelectedByRoom[room.id] ?? 0;
              return (
                <View key={room.id}>
                  {index > 0 && <Separator />}
                  <TouchableOpacity
                    className="flex-row items-center px-4 py-4"
                    activeOpacity={0.7}
                    onPress={() => router.push(`/jobs/${id}/rooms/${room.id}`)}
                  >
                    <View className="flex-1">
                      <Text className="text-base font-semibold text-foreground">{room.name}</Text>
                      <Text className="text-sm text-muted-foreground mt-0.5">
                        {count} item{count !== 1 ? 's' : ''}
                      </Text>
                    </View>
                    <Text className="text-muted-foreground text-xl leading-none">›</Text>
                  </TouchableOpacity>
                </View>
              );
            })}
            {roomCount > 0 && <Separator />}
            <View className="px-4 py-3">
              <Button
                variant="outline"
                size="sm"
                className="self-start"
                onPress={() => router.push(`/jobs/${id}/rooms/new`)}
              >
                + Add Room
              </Button>
            </View>
          </View>
        </View>

        {/* JOB-LEVEL ITEMS section */}
        <View className="px-4">
          <Text className="text-xs font-semibold text-hint uppercase tracking-widest mb-2">
            Job-Level Items
          </Text>
          <View className="bg-card rounded-2xl border border-border overflow-hidden">
            {jobLevelItems.map((item, index) => (
              <View key={item.id}>
                {index > 0 && <Separator />}
                <View className="flex-row items-center px-4 py-3">
                  <Text className="flex-1 text-base text-foreground">{item.name}</Text>
                  <View className="w-16 border border-border rounded-lg bg-muted items-center px-2 py-1.5">
                    <Text className="text-sm text-foreground text-center">
                      {item.quantity || '—'}
                    </Text>
                  </View>
                </View>
              </View>
            ))}
            {jobLevelItems.length > 0 && <Separator />}
            <View className="px-4 py-3">
              <Button
                variant="outline"
                size="sm"
                className="self-start"
                onPress={() => router.push(`/jobs/${id}/rooms/job`)}
              >
                + Edit Items
              </Button>
            </View>
          </View>
        </View>
      </ScrollView>
    </View>
  );
}
