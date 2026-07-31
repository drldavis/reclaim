import { ActivityIndicator, Pressable, ScrollView, TouchableOpacity, View } from 'react-native';
import { Stack, useRouter } from 'expo-router';
import { Ionicons } from '@expo/vector-icons';
import { useJobsList } from '../../lib/hooks/useJobsList';
import { useTheme } from '../../lib/theme-context';
import { Text, FAB, EmptyState, ListCard, StatusPill } from '../../components/ui';

type Job = {
  id: string;
  insured_first_name: string | null;
  insured_last_name: string | null;
  property_address: string | null;
  date_of_loss: string | null;
  status: 'active' | 'completed' | 'archived';
  rooms: { id: string; name: string }[];
};

function insuredDisplayName(job: Job): string {
  const parts = [job.insured_first_name, job.insured_last_name].filter(Boolean);
  return parts.length > 0 ? parts.join(' ') : '(No name)';
}

function formatLossDate(dateStr: string): string {
  const [year, month, day] = dateStr.split('-').map(Number);
  return new Date(year, month - 1, day).toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
  });
}

function metaLine(job: Job): string | null {
  const parts: string[] = [];
  if (job.date_of_loss) parts.push(`Loss: ${formatLossDate(job.date_of_loss)}`);
  const count = job.rooms?.length ?? 0;
  if (count > 0) parts.push(`${count} ${count === 1 ? 'room' : 'rooms'}`);
  return parts.length > 0 ? parts.join(' · ') : null;
}

function JobRow({ job, onPress, isLast }: { job: Job; onPress: () => void; isLast: boolean }) {
  const meta = metaLine(job);
  return (
    <TouchableOpacity
      onPress={onPress}
      activeOpacity={0.7}
      className={`flex-row items-center px-4 py-3.5${!isLast ? ' border-b border-border-muted' : ''}`}
    >
      <View
        className={`w-2 h-2 rounded-full mr-3 flex-shrink-0 ${job.status === 'active' ? 'bg-primary' : 'bg-neutral-500'}`}
      />
      <View className="flex-1">
        <Text className="text-body font-semibold text-foreground">
          {insuredDisplayName(job)}
        </Text>
        {job.property_address ? (
          <Text className="text-caption text-muted-foreground mt-0.5">{job.property_address}</Text>
        ) : null}
        {meta ? (
          <Text className="text-micro text-hint mt-0.5">{meta}</Text>
        ) : null}
      </View>
      <View className="flex-row items-center gap-2 ml-3">
        {job.status !== 'active' ? (
          <StatusPill status={job.status} />
        ) : null}
        <Text className="text-muted-foreground text-subhead">›</Text>
      </View>
    </TouchableOpacity>
  );
}

function Section({
  label,
  jobs,
  onJobPress,
}: {
  label: string;
  jobs: Job[];
  onJobPress: (id: string) => void;
}) {
  return (
    <View className="mb-5">
      <Text className="text-micro font-semibold tracking-wider text-hint uppercase px-6 pb-2">
        {label}
      </Text>
      <ListCard className="mx-4 border-border-muted">
        {jobs.map((job, index) => (
          <JobRow
            key={job.id}
            job={job}
            onPress={() => onJobPress(job.id)}
            isLast={index === jobs.length - 1}
          />
        ))}
      </ListCard>
    </View>
  );
}

export default function JobsListScreen() {
  const router = useRouter();
  const colors = useTheme();
  const { jobs, isLoading, error } = useJobsList();

  const activeJobs = jobs.filter((j) => j.status === 'active');
  const otherJobs = jobs.filter((j) => j.status !== 'active');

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
      <Stack.Screen
        options={{
          headerRight: () => (
            <Pressable
              onPress={() => router.push('/settings')}
              accessibilityLabel="Settings"
              style={{ width: 44, height: 44, alignItems: 'center', justifyContent: 'center' }}
            >
              <Ionicons name="settings-outline" size={20} color={colors.foreground} />
            </Pressable>
          ),
        }}
      />
      <ScrollView
        contentContainerStyle={{ paddingTop: 16, paddingBottom: 120 }}
        showsVerticalScrollIndicator={false}
      >
        {jobs.length === 0 ? (
          <View className="flex-1 items-center justify-center pt-24">
            <EmptyState title="No jobs yet" subtitle="Tap New Job to create your first job" />
          </View>
        ) : (
          <>
            {activeJobs.length > 0 && (
              <Section
                label={`ACTIVE (${activeJobs.length})`}
                jobs={activeJobs}
                onJobPress={(id) => router.push(`/jobs/${id}`)}
              />
            )}
            {otherJobs.length > 0 && (
              <Section
                label="OTHER"
                jobs={otherJobs}
                onJobPress={(id) => router.push(`/jobs/${id}`)}
              />
            )}
          </>
        )}
      </ScrollView>

      <FAB label="New Job" onPress={() => router.push('/jobs/new')} />
    </View>
  );
}
