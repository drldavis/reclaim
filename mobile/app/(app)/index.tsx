import { useEffect, useRef, useState } from 'react';
import { ActivityIndicator, Pressable, ScrollView, TouchableOpacity, View } from 'react-native';
import { Stack, useRouter } from 'expo-router';
import { Ionicons } from '@expo/vector-icons';
import { useJobsList } from '../../lib/hooks/useJobsList';
import { useTheme } from '../../lib/theme-context';
import { Text, FAB, EmptyState, Input, ListCard, StatusPill } from '../../components/ui';

// How close to the bottom of the list (in px) a scroll must land before the
// next page is requested. Large enough to start the fetch before the user
// reaches the end, so the new rows are usually there by the time they arrive.
const LOAD_MORE_THRESHOLD_PX = 400;

// How long typing must pause before a search term is committed to a request.
const SEARCH_DEBOUNCE_MS = 300;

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
  const scrollViewRef = useRef<ScrollView>(null);
  const [searchInput, setSearchInput] = useState('');
  const [debouncedSearch, setDebouncedSearch] = useState('');
  const {
    jobs,
    isLoading,
    error,
    fetchNextPage,
    hasNextPage,
    isFetchingNextPage,
  } = useJobsList(debouncedSearch);

  // Commit the term trimmed, so the client agrees with the server about what
  // counts as searching: the service treats a whitespace-only term as no filter
  // at all. Untrimmed, typing a single space would return every job while the
  // screen showed the no-match state, and "smith " would get its own cache
  // entry separate from "smith".
  useEffect(() => {
    const timeout = setTimeout(() => {
      scrollViewRef.current?.scrollTo({ y: 0, animated: false });
      setDebouncedSearch(searchInput.trim());
    }, SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timeout);
  }, [searchInput]);

  const activeJobs = jobs.filter((j) => j.status === 'active');
  const otherJobs = jobs.filter((j) => j.status !== 'active');

  // Branch order matters: the loading and error states must win over the empty
  // states, or a cold start renders "No jobs yet" for the whole first request.
  function renderListContent() {
    if (isLoading) {
      return (
        <View className="items-center justify-center pt-24">
          <ActivityIndicator />
        </View>
      );
    }
    if (error) {
      return (
        <View className="items-center justify-center pt-24">
          <Text className="text-destructive text-center p-6">{error.message}</Text>
        </View>
      );
    }
    if (jobs.length === 0) {
      return (
        <View className="flex-1 items-center justify-center pt-24">
          {debouncedSearch ? (
            <EmptyState
              title="No jobs found"
              subtitle={`No jobs match “${debouncedSearch}”`}
            />
          ) : (
            <EmptyState title="No jobs yet" subtitle="Tap New Job to create your first job" />
          )}
        </View>
      );
    }
    return (
      <>
        {activeJobs.length > 0 && (
          <Section
            label={`ACTIVE (${activeJobs.length})`}
            jobs={activeJobs}
            onJobPress={(id) => router.push(`/jobs/${id}`)}
          />
        )}
        {otherJobs.length > 0 && (
          <Section label="OTHER" jobs={otherJobs} onJobPress={(id) => router.push(`/jobs/${id}`)} />
        )}
      </>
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
      <View className="px-4 pt-4">
        <Input
          value={searchInput}
          onChangeText={setSearchInput}
          placeholder="Search jobs"
          accessibilityLabel="Search jobs"
          autoCorrect={false}
          autoCapitalize="none"
          returnKeyType="search"
          trailingAccessory={
            searchInput ? (
              <Pressable
                onPress={() => {
                  scrollViewRef.current?.scrollTo({ y: 0, animated: false });
                  setSearchInput('');
                  setDebouncedSearch('');
                }}
                accessibilityLabel="Clear search"
                style={{ width: 44, height: 44, alignItems: 'center', justifyContent: 'center' }}
              >
                <Text className="text-muted-foreground text-body">✕</Text>
              </Pressable>
            ) : undefined
          }
        />
      </View>
      <ScrollView
        ref={scrollViewRef}
        contentContainerStyle={{ paddingTop: 16, paddingBottom: 120 }}
        showsVerticalScrollIndicator={false}
        // Without this, the default 'never' means the first tap on a result
        // only dismisses the keyboard and never reaches the row — so tapping a
        // job you just searched for does nothing until you tap it twice.
        keyboardShouldPersistTaps="handled"
        scrollEventThrottle={16}
        onScroll={({ nativeEvent }) => {
          const nearBottom =
            nativeEvent.layoutMeasurement.height + nativeEvent.contentOffset.y >=
            nativeEvent.contentSize.height - LOAD_MORE_THRESHOLD_PX;
          if (nearBottom && hasNextPage && !isFetchingNextPage) {
            void fetchNextPage();
          }
        }}
      >
        {renderListContent()}
        {isFetchingNextPage ? (
          <View className="items-center py-4">
            <ActivityIndicator />
          </View>
        ) : null}
      </ScrollView>

      <FAB label="New Job" onPress={() => router.push('/jobs/new')} />
    </View>
  );
}
