import { File, Paths } from "expo-file-system";
import {
  Stack,
  useLocalSearchParams,
  useNavigation,
  useRouter,
} from "expo-router";
import * as Sharing from "expo-sharing";
import { useCallback, useEffect, useLayoutEffect, useState } from "react";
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
} from "../../../../components/ui";
import {
  STATUS_CONFIG,
  type Status,
} from "../../../../components/ui/status-pill";
import { SelectItemSheet } from "../../../../components/SelectItemSheet";
import { LineItemSheet } from "../../../../components/LineItemSheet";
import { useApiClient } from "../../../../lib/api";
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
  paddingHorizontal: 8,
  paddingVertical: 4,
};

type FieldValues = {
  insured_first_name: string;
  insured_last_name: string;
  insured_phone: string;
  property_address: string;
  date_of_loss: string;
  insurance_company: string;
  claim_number: string;
  adjuster_name: string;
  adjuster_phone: string;
};

export default function JobDetailScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const router = useRouter();
  const navigation = useNavigation();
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
  const api = useApiClient();
  const generatePdf = useGenerateJobPdf(id);
  const [isSharingPdf, setIsSharingPdf] = useState(false);

  const [statusOpen, setStatusOpen] = useState(false);
  const [jobItemsSheetVisible, setJobItemsSheetVisible] = useState(false);
  const [jobItemSheetItem, setJobItemSheetItem] = useState<RoomViewItem | null>(
    null,
  );
  const [pendingStatus, setPendingStatus] = useState<Status | null>(null);
  const [isEditing, setIsEditing] = useState(false);
  const [isSaving, setIsSaving] = useState(false);

  const [fieldValues, setFieldValues] = useState<FieldValues>({
    insured_first_name: "",
    insured_last_name: "",
    insured_phone: "",
    property_address: "",
    date_of_loss: "",
    insurance_company: "",
    claim_number: "",
    adjuster_name: "",
    adjuster_phone: "",
  });

  useEffect(() => {
    if (job) {
      setFieldValues({
        insured_first_name: job.insured_first_name ?? "",
        insured_last_name: job.insured_last_name ?? "",
        insured_phone: job.insured_phone ?? "",
        property_address: job.property_address ?? "",
        date_of_loss: job.date_of_loss ?? "",
        insurance_company: job.insurance_company ?? "",
        claim_number: job.claim_number ?? "",
        adjuster_name: job.adjuster_name ?? "",
        adjuster_phone: job.adjuster_phone ?? "",
      });
    }
  }, [job?.id]); // eslint-disable-line react-hooks/exhaustive-deps

  // Clear optimistic status once the server confirms (or reverts) the change
  useEffect(() => {
    setPendingStatus(null);
  }, [job?.status]);

  function handleFieldChange(field: keyof FieldValues, value: string) {
    setFieldValues((prev) => ({ ...prev, [field]: value }));
  }

  const handleCancel = useCallback(() => {
    if (job) {
      setFieldValues({
        insured_first_name: job.insured_first_name ?? "",
        insured_last_name: job.insured_last_name ?? "",
        insured_phone: job.insured_phone ?? "",
        property_address: job.property_address ?? "",
        date_of_loss: job.date_of_loss ?? "",
        insurance_company: job.insurance_company ?? "",
        claim_number: job.claim_number ?? "",
        adjuster_name: job.adjuster_name ?? "",
        adjuster_phone: job.adjuster_phone ?? "",
      });
    }
    setIsEditing(false);
  }, [job]);

  const handleSave = useCallback(() => {
    if (!job) return;
    setIsSaving(true);
    updateJob.mutate(
      {
        insured_first_name: fieldValues.insured_first_name || null,
        insured_last_name: fieldValues.insured_last_name || null,
        insured_phone: fieldValues.insured_phone || null,
        property_address: fieldValues.property_address || null,
        date_of_loss: fieldValues.date_of_loss || null,
        insurance_company: fieldValues.insurance_company || null,
        claim_number: fieldValues.claim_number || null,
        adjuster_name: fieldValues.adjuster_name || null,
        adjuster_phone: fieldValues.adjuster_phone || null,
      },
      {
        onSuccess: () => {
          setIsSaving(false);
          setIsEditing(false);
        },
        onError: () => {
          setIsSaving(false);
        },
      },
    );
  }, [job, fieldValues, updateJob]);

  useLayoutEffect(() => {
    navigation.setOptions({
      gestureEnabled: !isEditing,
      ...(isEditing
        ? {
            headerLeft: () => (
              <Pressable onPress={handleCancel} style={headerActionStyle}>
                <Text className="text-body text-primary text-center">
                  Cancel
                </Text>
              </Pressable>
            ),
          }
        : {
            headerLeft: () => <BackButton to="/" label="Jobs" />,
          }),
      headerRight: isEditing
        ? () => (
            <Pressable
              onPress={handleSave}
              disabled={isSaving}
              style={headerActionStyle}
            >
              <Text
                className={`text-body font-semibold text-center ${isSaving ? "text-hint" : "text-primary"}`}
              >
                {isSaving ? "Saving…" : "Save"}
              </Text>
            </Pressable>
          )
        : () => (
            <Pressable
              onPress={() => setIsEditing(true)}
              style={headerActionStyle}
            >
              <Text className="text-body text-primary text-center">Edit</Text>
            </Pressable>
          ),
    });
  }, [navigation, isEditing, isSaving, handleCancel, handleSave]);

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

  return (
    <View className="flex-1 bg-background">
      <Stack.Screen />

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
            <Pressable onPress={() => Keyboard.dismiss()}>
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
                    value={fieldValues.insured_first_name}
                    placeholder="Jane"
                    onChangeText={(v) =>
                      handleFieldChange("insured_first_name", v)
                    }
                    readOnly={!isEditing}
                  />
                  <FieldRow
                    label="Last Name"
                    value={fieldValues.insured_last_name}
                    placeholder="Smith"
                    onChangeText={(v) =>
                      handleFieldChange("insured_last_name", v)
                    }
                    readOnly={!isEditing}
                  />
                  <FieldRow
                    label="Phone"
                    value={fieldValues.insured_phone}
                    placeholder="(555) 000-0000"
                    keyboardType="phone-pad"
                    onChangeText={(v) => handleFieldChange("insured_phone", v)}
                    readOnly={!isEditing}
                  />
                  <FieldRow
                    label="Address"
                    value={fieldValues.property_address}
                    placeholder="123 Main St, City, ST"
                    onChangeText={(v) =>
                      handleFieldChange("property_address", v)
                    }
                    readOnly={!isEditing}
                  />
                  <FieldRow
                    label="Date of Loss"
                    value={fieldValues.date_of_loss}
                    placeholder="MM/DD/YYYY"
                    onChangeText={(v) => handleFieldChange("date_of_loss", v)}
                    readOnly={!isEditing}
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
                    value={fieldValues.insurance_company}
                    placeholder="Insurance Co."
                    onChangeText={(v) =>
                      handleFieldChange("insurance_company", v)
                    }
                    readOnly={!isEditing}
                  />
                  <FieldRow
                    label="Claim #"
                    value={fieldValues.claim_number}
                    placeholder="CL-2025-XXXXX"
                    onChangeText={(v) => handleFieldChange("claim_number", v)}
                    readOnly={!isEditing}
                  />
                  <FieldRow
                    label="Adjuster"
                    value={fieldValues.adjuster_name}
                    placeholder="Last, First"
                    onChangeText={(v) => handleFieldChange("adjuster_name", v)}
                    readOnly={!isEditing}
                  />
                  <FieldRow
                    label="Adj. Phone"
                    value={fieldValues.adjuster_phone}
                    placeholder="(555) 000-0000"
                    keyboardType="phone-pad"
                    onChangeText={(v) => handleFieldChange("adjuster_phone", v)}
                    readOnly={!isEditing}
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
                <View className="flex-row gap-3">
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
                </View>
              </View>

              {/* DELETE — detached from EXPORT by a divider so the
                  destructive action reads as its own zone */}
              {!isEditing && (
                <>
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
                </>
              )}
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
