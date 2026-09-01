import { Stack, useLocalSearchParams, useRouter } from "expo-router";
import { useEffect, useState } from "react";
import {
  ActivityIndicator,
  Keyboard,
  Pressable,
  ScrollView,
  View,
} from "react-native";
import {
  BackButton,
  Button,
  ListCard,
  ListItem,
  Separator,
  StatusPill,
  Text,
  formatDisplayDate,
} from "../../../../components/ui";
import {
  STATUS_CONFIG,
  type Status,
} from "../../../../components/ui/status-pill";
import { SelectItemSheet } from "../../../../components/SelectItemSheet";
import { LineItemSheet } from "../../../../components/LineItemSheet";
import { ExportActionCard } from "../../../../components/ExportActionCard";
import { WaterCategorySelector } from "../../../../components/WaterCategorySelector";
import {
  JOB_ITEMS,
  findCatalogItem,
  unitForValue,
} from "../../../../lib/catalogItems";
import { useDemoSheetExport } from "../../../../lib/hooks/useDemoSheetExport";
import { useJobDetail } from "../../../../lib/hooks/useJobDetail";
import { usePhotoExport } from "../../../../lib/hooks/usePhotoExport";
import { useJobLineItemSummary } from "../../../../lib/hooks/useJobLineItemSummary";
import { useHumidityReadings } from "../../../../lib/hooks/useHumidityReadings";
import { formatShortDate } from "../../../../lib/dates";
import {
  useRoomView,
  type RoomViewItem,
} from "../../../../lib/hooks/useRoomView";
import { useUpdateJob } from "../../../../lib/hooks/useUpdateJob";
import { useUpdateJobWaterCategory } from "../../../../lib/hooks/useUpdateJobWaterCategory";

const headerActionStyle = {
  alignItems: "center" as const,
  justifyContent: "center" as const,
  minWidth: 80,
  minHeight: 44,
  paddingHorizontal: 8,
};

export default function JobDetailScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const router = useRouter();
  const { job, isLoading: jobLoading, error } = useJobDetail(id);
  const {
    itemSelectedByRoom,
    isLoading: summaryLoading,
  } = useJobLineItemSummary(id);
  const {
    selectedItemNames: selectedJobItemNames,
    items: jobLevelItems,
    saveValue: saveJobItemValue,
    addItem: addJobItem,
    removeItem: removeJobItem,
  } = useRoomView(id, "job");
  const updateJob = useUpdateJob(id);
  const updateWaterCategory = useUpdateJobWaterCategory(id);
  const demoSheetExport = useDemoSheetExport(id);
  const photoExport = usePhotoExport(id);
  const humidityReadings = useHumidityReadings(id);

  const [statusOpen, setStatusOpen] = useState(false);
  const [jobItemsSheetVisible, setJobItemsSheetVisible] = useState(false);
  const [jobItemSheetItem, setJobItemSheetItem] = useState<RoomViewItem | null>(
    null,
  );
  const [pendingStatus, setPendingStatus] = useState<Status | null>(null);

  // Clear optimistic status once the server confirms (or reverts) the change
  useEffect(() => {
    setPendingStatus(null);
  }, [job?.status]);

  const displayStatus = pendingStatus ?? job?.status ?? "active";
  const roomCount = job?.rooms.length ?? 0;

  // The two exports are independent, but iOS cannot present a second share
  // sheet over the first, so the cards go inert while either is running.
  const isExporting = demoSheetExport.isSharing || photoExport.isSharing;

  const photoTally = `${photoExport.photoCount} photo${photoExport.photoCount === 1 ? "" : "s"}`;
  // Only surfaced when it changes whether the user starts the export now.
  const photosSubtitle = photoExport.isSlowExport
    ? "Large export — may take a few minutes"
    : undefined;

  const insuranceLine = [
    job?.insurance_company,
    job?.claim_number && `Claim ${job.claim_number}`,
  ]
    .filter(Boolean)
    .join(" · ");
  const adjusterContact = [job?.adjuster_name, job?.adjuster_phone]
    .filter(Boolean)
    .join(" · ");

  // Labelled because the values are not all self-describing on their own — a
  // lone address or phone number reads as a mystery string without one.
  const detailRows = [
    { label: "Address", value: job?.property_address },
    { label: "Phone", value: job?.insured_phone },
    {
      label: "Loss",
      value: job?.date_of_loss ? formatDisplayDate(job.date_of_loss) : null,
    },
    { label: "Insurance", value: insuranceLine },
    { label: "Adjuster", value: adjusterContact },
  ].filter(
    (row): row is { label: string; value: string } => !!row.value,
  );

  const humidityReadingsSubtitle = humidityReadings.isLoading
    ? "Loading readings…"
    : humidityReadings.error || !humidityReadings.data
      ? "Couldn’t load · Tap to retry"
      : `${humidityReadings.data.entries.length} reading${humidityReadings.data.entries.length === 1 ? "" : "s"}${
          humidityReadings.data.latest_logged_date
            ? ` · Latest ${formatShortDate(humidityReadings.data.latest_logged_date)}`
            : ""
        }`;

  return (
    <View className="flex-1 bg-background">
      <Stack.Screen
        options={{
          headerLeft: () => <BackButton fallbackHref="/" label="Jobs" />,
          headerRight: () => (
            <Pressable
              onPress={() => router.push(`/jobs/${id}/edit`)}
              style={headerActionStyle}
            >
              <Text className="text-body text-primary text-center">Edit</Text>
            </Pressable>
          ),
        }}
      />

      {/* Backdrop to close status dropdown when tapping outside */}
      {statusOpen && (
        <Pressable
          className="absolute inset-0 z-40"
          onPress={() => setStatusOpen(false)}
        />
      )}

      {jobLoading || summaryLoading ? (
        <View className="flex-1 items-center justify-center">
          <ActivityIndicator size="large" />
        </View>
      ) : error || !job ? (
        <View className="flex-1 items-center justify-center">
          <Text className="text-body text-muted-foreground">
            {error?.message ?? "Job not found."}
          </Text>
        </View>
      ) : (
        <>
          {/* Name + status row */}
          <View className="px-4 pt-5 flex-row items-start justify-between gap-3">
            <Text className="text-display font-bold text-foreground flex-1">
              {[job.insured_first_name, job.insured_last_name]
                .filter(Boolean)
                .join(" ") || "(No name)"}
            </Text>

            {/* Status pill + dropdown — z-50 so dropdown floats above scroll content */}
            <View className="z-50 mt-1">
              <Pressable onPress={() => setStatusOpen((o) => !o)}>
                <StatusPill
                  status={displayStatus}
                  chevron={statusOpen ? "up" : "down"}
                />
              </Pressable>

              {statusOpen && (
                <View
                  className="absolute right-0 bg-card border border-border rounded-xl overflow-hidden z-50"
                  style={{ top: "100%", marginTop: 6, minWidth: 140 }}
                >
                  {(Object.keys(STATUS_CONFIG) as Status[]).map((s) => {
                    const cfg = STATUS_CONFIG[s];
                    const isSelected = displayStatus === s;
                    return (
                      <Pressable
                        key={s}
                        className={`flex-row items-center gap-2.5 px-5 py-4 ${isSelected ? "bg-muted/50" : ""}`}
                        onPress={() => {
                          setPendingStatus(s);
                          updateJob.mutate(
                            { status: s },
                            {
                              onError: () => setPendingStatus(null),
                            },
                          );
                          setStatusOpen(false);
                        }}
                      >
                        <View
                          className={`w-1.5 h-1.5 rounded-full ${cfg.dot}`}
                        />
                        <Text
                          className={`text-footnote font-semibold uppercase ${isSelected ? cfg.text : "text-hint"}`}
                        >
                          {s}
                        </Text>
                      </Pressable>
                    );
                  })}
                </View>
              )}
            </View>
          </View>

          {/* Divider */}
          <View className="h-px bg-border mt-3" />

          <ScrollView
            contentContainerStyle={{ paddingBottom: 40 }}
            onScrollBeginDrag={() => setStatusOpen(false)}
            automaticallyAdjustContentInsets={false}
            scrollIndicatorInsets={{ top: 0 }}
            keyboardShouldPersistTaps="handled"
            keyboardDismissMode="on-drag"
          >
            <Pressable onPress={() => Keyboard.dismiss()} accessible={false}>
              <WaterCategorySelector
                value={job.water_category}
                onSelect={(category) => updateWaterCategory.mutateAsync(category)}
              />

              {/* DAILY READINGS */}
              <View className="px-4 pt-6">
                <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-2">
                  Daily Readings
                </Text>
                <ListCard>
                  <Pressable
                    className="flex-row items-center px-4 py-4 min-h-16"
                    onPress={() => {
                      if (humidityReadings.error) {
                        void humidityReadings.refetch();
                        return;
                      }
                      router.push(`/jobs/${id}/humidity-readings`);
                    }}
                    accessibilityRole="button"
                    accessibilityLabel={`Open Daily Humidity Readings. ${humidityReadingsSubtitle}`}
                  >
                    <View className="flex-1">
                      <Text className="text-body font-semibold text-foreground">
                        Daily Humidity Readings
                      </Text>
                      <Text className="text-footnote text-muted-foreground mt-0.5">
                        {humidityReadingsSubtitle}
                      </Text>
                    </View>
                    <Text className="text-muted-foreground text-title leading-none">›</Text>
                  </Pressable>
                </ListCard>
              </View>

              {/* ROOMS */}
              <View className="px-4 pt-6">
                <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-2">
                  Rooms
                </Text>
                {roomCount > 0 && (
                  <ListCard>
                    {job.rooms.map((room, index) => {
                      const count = itemSelectedByRoom[room.id] ?? 0;
                      return (
                        <View key={room.id}>
                          {index > 0 && <Separator />}
                          <Pressable
                            className="flex-row items-center px-4 py-4"
                            onPress={() =>
                              router.push(`/jobs/${id}/rooms/${room.id}`)
                            }
                          >
                            <View className="flex-1">
                              <Text className="text-body font-semibold text-foreground">
                                {room.name}
                              </Text>
                              <Text className="text-footnote text-muted-foreground mt-0.5">
                                {count} item{count !== 1 ? "s" : ""}
                              </Text>
                            </View>
                            <Text className="text-muted-foreground text-title leading-none">
                              ›
                            </Text>
                          </Pressable>
                        </View>
                      );
                    })}
                  </ListCard>
                )}
                <View className="py-3">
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

              {/* JOB-LEVEL ITEMS */}
              <View className="px-4 pt-4">
                <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-2">
                  Job-Level Items
                </Text>
                {jobLevelItems.length > 0 && (
                  <ListCard>
                    {jobLevelItems.map((item, index) => {
                      const catalogItem = findCatalogItem(item.itemName);
                      const unit = catalogItem
                        ? unitForValue(catalogItem, item.value.selections)
                        : null;
                      return (
                        <View key={item.lineItemId}>
                          {index > 0 && <Separator />}
                          <ListItem
                            title={item.itemName}
                            onPress={() => setJobItemSheetItem(item)}
                            trailing={
                              <Text className="text-footnote text-muted-foreground">
                                {item.value.count
                                  ? `${item.value.count}${unit ? ` ${unit}` : ""}`
                                  : "—"}
                              </Text>
                            }
                            className="bg-card"
                          />
                        </View>
                      );
                    })}
                  </ListCard>
                )}
                <View className="py-3">
                  <Button
                    variant="outline"
                    size="sm"
                    className="self-start"
                    onPress={() => setJobItemsSheetVisible(true)}
                  >
                    + Add Job Items
                  </Button>
                </View>
              </View>

              {/* DETAILS — the facts checked on site, as plain lines. The full
                  field set lives on the Edit screen rather than being mirrored
                  read-only here. */}
              {detailRows.length > 0 && (
                <View className="px-4 pt-4">
                  <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-2">
                    Details
                  </Text>
                  {/* Deliberately uncarded: cards on this screen mean "tappable"
                      (rooms, items, exports), and these are reference facts. */}
                  {detailRows.map(({ label, value }) => (
                    <View key={label} className="flex-row py-1">
                      <Text className="text-body text-hint w-24">{label}</Text>
                      <Text className="text-body text-foreground-secondary flex-1">
                        {value}
                      </Text>
                    </View>
                  ))}
                </View>
              )}

              {/* EXPORTS */}
              <View className="px-4 pt-4">
                <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-2">
                  Exports
                </Text>
                <View className="gap-3">
                  <ExportActionCard
                    title="Share Demo Sheet"
                    variant="primary"
                    isRunning={demoSheetExport.isSharing}
                    isDisabled={isExporting}
                    onPress={demoSheetExport.share}
                  />
                  {photoExport.photoCount > 0 && (
                    <ExportActionCard
                      title={`Share ${photoTally}`}
                      subtitle={photosSubtitle}
                      isRunning={photoExport.isSharing}
                      isDisabled={isExporting}
                      onPress={photoExport.share}
                    />
                  )}
                </View>
              </View>
            </Pressable>
          </ScrollView>

          <SelectItemSheet
            visible={jobItemsSheetVisible}
            title="Job-Level Items"
            items={JOB_ITEMS.filter(
              (item) => !selectedJobItemNames.includes(item.name),
            )}
            selectedItems={[]}
            onConfirm={async (names) => {
              await Promise.all(names.map((name) => addJobItem(name)));
            }}
            onClose={() => setJobItemsSheetVisible(false)}
          />

          <LineItemSheet
            visible={jobItemSheetItem !== null}
            item={jobItemSheetItem}
            catalogItem={
              jobItemSheetItem
                ? findCatalogItem(jobItemSheetItem.itemName)
                : null
            }
            onSave={saveJobItemValue}
            onDelete={removeJobItem}
            onClose={() => setJobItemSheetItem(null)}
          />
        </>
      )}
    </View>
  );
}
