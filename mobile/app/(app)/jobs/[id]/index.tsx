import { Directory, File, Paths } from "expo-file-system";
import { Stack, useLocalSearchParams, useRouter } from "expo-router";
import * as Sharing from "expo-sharing";
import { useEffect, useState } from "react";
import {
  ActivityIndicator,
  Alert,
  Keyboard,
  Pressable,
  ScrollView,
  View,
} from "react-native";
import {
  BackButton,
  Button,
  FieldRow,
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
import { ApiError, useApiClient } from "../../../../lib/api";
import {
  JOB_ITEMS,
  findCatalogItem,
  unitForValue,
} from "../../../../lib/catalogItems";
import {
  useGenerateJobPdf,
  type JobPdf,
} from "../../../../lib/hooks/useGenerateJobPdf";
import { useDeleteJob } from "../../../../lib/hooks/useDeleteJob";
import { useJobDetail } from "../../../../lib/hooks/useJobDetail";
import { useJobExportStatus } from "../../../../lib/hooks/useJobExportStatus";
import { useJobLineItemSummary } from "../../../../lib/hooks/useJobLineItemSummary";
import {
  useRoomView,
  type RoomViewItem,
} from "../../../../lib/hooks/useRoomView";
import { useUpdateJob } from "../../../../lib/hooks/useUpdateJob";
import { logger } from "../../../../lib/logger";

const headerActionStyle = {
  alignItems: "center" as const,
  justifyContent: "center" as const,
  minWidth: 80,
  minHeight: 44,
  paddingHorizontal: 8,
};

function pendingExportMessage(pendingCount: number | null) {
  if (pendingCount === null || pendingCount < 1) {
    return "Photos are still uploading. Export anyway?";
  }

  const noun = pendingCount === 1 ? "photo" : "photos";
  const verb = pendingCount === 1 ? "is" : "are";
  return `${pendingCount} ${noun} ${verb} still uploading. Export anyway?`;
}

export default function JobDetailScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const router = useRouter();
  const { job, isLoading: jobLoading, error } = useJobDetail(id);
  const {
    itemSelectedByRoom,
    totalLineItems,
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
  const deleteJob = useDeleteJob(id);
  const exportStatus = useJobExportStatus(id);
  const api = useApiClient();
  const generatePdf = useGenerateJobPdf(id);
  const [isSharingPdf, setIsSharingPdf] = useState(false);
  const [isExportingPhotos, setIsExportingPhotos] = useState(false);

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

  async function handleSharePdf() {
    setIsSharingPdf(true);
    try {
      // Presigned URLs expire, so always fetch a fresh one rather than caching
      const { url } = await api.get<JobPdf>(`/jobs/${id}/pdf`);
      const file = new File(Paths.cache, `demo-sheet-${id}.pdf`);
      if (file.exists) file.delete();
      await File.downloadFileAsync(url, file);
      await Sharing.shareAsync(file.uri, {
        mimeType: "application/pdf",
        UTI: "com.adobe.pdf",
      });
    } catch (err) {
      logger.error("failed to share pdf", err);
      Alert.alert(
        "Error",
        err instanceof Error ? err.message : "Failed to share PDF.",
      );
    } finally {
      setIsSharingPdf(false);
    }
  }

  function confirmPendingExport(pendingCount: number | null) {
    return new Promise<boolean>((resolve) => {
      Alert.alert(
        "Photos Still Uploading",
        pendingExportMessage(pendingCount),
        [
          {
            text: "Cancel",
            style: "cancel",
            onPress: () => resolve(false),
          },
          {
            text: "Export Anyway",
            onPress: () => resolve(true),
          },
        ],
        { onDismiss: () => resolve(false) },
      );
    });
  }

  function downloadPhotoExport(acknowledgePending = false) {
    const acknowledgement = acknowledgePending
      ? "?acknowledge_pending=true"
      : "";
    return api.downloadFile(
      `/jobs/${id}/images.zip${acknowledgement}`,
      new Directory(Paths.cache),
    );
  }

  async function refreshPendingPhotoCount() {
    try {
      const refreshedStatus = await exportStatus.refetch();
      if (refreshedStatus.error) {
        logger.error(
          "failed to fetch pending photo count",
          refreshedStatus.error,
        );
        return null;
      }
      return refreshedStatus.data?.pending_count ?? null;
    } catch (statusError) {
      logger.error("failed to fetch pending photo count", statusError);
      return null;
    }
  }

  async function downloadConfirmedPhotoExport() {
    try {
      return await downloadPhotoExport();
    } catch (err) {
      if (!(err instanceof ApiError) || err.status !== 409) throw err;

      const pendingCount = await refreshPendingPhotoCount();
      if (!(await confirmPendingExport(pendingCount))) return null;
      return downloadPhotoExport(true);
    }
  }

  async function sharePhotoExport(file: File) {
    try {
      // Opens the native share sheet and waits until the user finishes or
      // dismisses it, so the downloaded archive remains available throughout.
      await Sharing.shareAsync(file.uri, {
        mimeType: "application/zip",
        UTI: "public.zip-archive",
      });
    } finally {
      // The zip is named after the insured, not the export, so idempotent
      // downloads only ever overwrite the same job's file — exporting several
      // jobs would otherwise leave a cached zip per job, each potentially
      // hundreds of MB. iOS copies the file during the share itself, so it is
      // safe to drop once shareAsync settles.
      if (file.exists) file.delete();
    }
  }

  async function handleExportPhotos() {
    setIsExportingPhotos(true);
    try {
      const file = await downloadConfirmedPhotoExport();
      if (file) await sharePhotoExport(file);
    } catch (err) {
      logger.error("failed to export photos", err);
      Alert.alert(
        "Error",
        err instanceof Error ? err.message : "Failed to export photos.",
      );
    } finally {
      setIsExportingPhotos(false);
    }
  }

  function handleDeleteJob() {
    if (!job) return;
    const name =
      [job.insured_first_name, job.insured_last_name]
        .filter(Boolean)
        .join(" ") || "(No name)";
    const rooms = job.rooms.length;
    const stakes =
      rooms === 0 && totalLineItems === 0
        ? ""
        : ` ${rooms} room${rooms === 1 ? "" : "s"} and ${totalLineItems} line item${totalLineItems === 1 ? "" : "s"} will be deleted.`;
    Alert.alert(
      "Delete Job",
      `Permanently delete "${name}"?${stakes} This cannot be undone.`,
      [
        { text: "Cancel", style: "cancel" },
        {
          text: "Delete",
          style: "destructive",
          onPress: async () => {
            try {
              await deleteJob.mutateAsync();
              router.back();
            } catch {
              // Global mutation error handler surfaces the failure; swallow
              // here so we stay on the screen instead of navigating back.
            }
          },
        },
      ],
    );
  }

  const displayStatus = pendingStatus ?? job?.status ?? "active";
  const roomCount = job?.rooms.length ?? 0;
  const hasPdf = !!job?.pdf_generated_at;
  const exportingPhotoCount = exportStatus.data?.photo_count ?? 0;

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
              {/* ROOMS */}
              <View className="px-4 pt-4">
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

              {/* JOB DETAILS */}
              <View className="px-4 pt-4">
                <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-2">
                  Job Details
                </Text>
                <ListCard>
                  <FieldRow
                    label="First Name"
                    value={job.insured_first_name ?? ""}
                    readOnly
                  />
                  <FieldRow
                    label="Last Name"
                    value={job.insured_last_name ?? ""}
                    readOnly
                  />
                  <FieldRow
                    label="Phone"
                    value={job.insured_phone ?? ""}
                    readOnly
                  />
                  <FieldRow
                    label="Address"
                    value={job.property_address ?? ""}
                    readOnly
                  />
                  <FieldRow
                    label="Date of Loss"
                    value={formatDisplayDate(job.date_of_loss ?? "")}
                    readOnly
                    last
                  />
                </ListCard>
              </View>

              {/* INSURANCE */}
              <View className="px-4 pt-4">
                <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-2">
                  Insurance
                </Text>
                <ListCard>
                  <FieldRow
                    label="Company"
                    value={job.insurance_company ?? ""}
                    readOnly
                  />
                  <FieldRow
                    label="Claim #"
                    value={job.claim_number ?? ""}
                    readOnly
                  />
                  <FieldRow
                    label="Adjuster"
                    value={job.adjuster_name ?? ""}
                    readOnly
                  />
                  <FieldRow
                    label="Adj. Phone"
                    value={job.adjuster_phone ?? ""}
                    readOnly
                    last
                  />
                </ListCard>
              </View>

              {/* EXPORT */}
              <View className="px-4 pt-4">
                <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-2">
                  Export
                </Text>
                {hasPdf && (
                  <Text className="text-footnote text-muted-foreground mb-3">
                    Last generated{" "}
                    {new Date(job.pdf_generated_at!).toLocaleString()}
                  </Text>
                )}
                {exportingPhotoCount >= 10 && (
                  <Text className="text-footnote text-muted-foreground mb-3">
                    Exporting {exportingPhotoCount} photos — this may take a few
                    minutes.
                  </Text>
                )}
                <View className="flex-row flex-wrap gap-3">
                  <Button
                    variant={hasPdf ? "outline" : "default"}
                    size="sm"
                    loading={generatePdf.isPending}
                    onPress={() => generatePdf.mutate()}
                  >
                    {hasPdf ? "Regenerate" : "Generate PDF"}
                  </Button>
                  {hasPdf && (
                    <Button
                      size="sm"
                      loading={isSharingPdf}
                      onPress={handleSharePdf}
                    >
                      View / Share PDF
                    </Button>
                  )}
                  {exportingPhotoCount > 0 && (
                    <Button
                      size="sm"
                      loading={isExportingPhotos}
                      onPress={handleExportPhotos}
                    >
                      Export Photos
                    </Button>
                  )}
                </View>
              </View>

              {/* DELETE — detached from EXPORT by a divider so the
                  destructive action reads as its own zone */}
              <View className="h-px bg-border mt-12" />
              <View className="px-4 pt-8">
                <Button
                  variant="destructive"
                  loading={deleteJob.isPending}
                  onPress={handleDeleteJob}
                >
                  Delete Job
                </Button>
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
