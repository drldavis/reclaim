import {
  Stack,
  useLocalSearchParams,
  useNavigation,
  useRouter,
} from "expo-router";
import { useCallback, useEffect, useLayoutEffect, useState } from "react";
import { ActivityIndicator, Keyboard, Pressable, ScrollView, TextInput, View } from "react-native";
import {
  Button,
  FieldRow,
  Separator,
  StatusPill,
  Text,
} from "../../../../components/ui";
import {
  STATUS_CONFIG,
  type Status,
} from "../../../../components/ui/status-pill";
import { SelectItemSheet } from "../../../../components/SelectItemSheet";
import { JOB_ITEMS } from "../../../../lib/catalogItems";
import { useJobDetail } from "../../../../lib/hooks/useJobDetail";
import { useJobLineItemSummary } from "../../../../lib/hooks/useJobLineItemSummary";
import { useRoomView } from "../../../../lib/hooks/useRoomView";
import { useUpdateJob } from "../../../../lib/hooks/useUpdateJob";
import { useTheme } from "../../../../lib/theme-context";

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
    isLoading: summaryLoading,
  } = useJobLineItemSummary(id);
  const {
    selectedItemNames: selectedJobItemNames,
    confirmSelection: confirmJobItemSelection,
    items: jobLevelItems,
    updateQuantity: updateJobItemQuantity,
    saveQuantity: saveJobItemQuantity,
    isSavingById: jobItemSavingById,
  } = useRoomView(id, "job");
  const updateJob = useUpdateJob(id);
  const colors = useTheme();

  const [statusOpen, setStatusOpen] = useState(false);
  const [jobItemsSheetVisible, setJobItemsSheetVisible] = useState(false);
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
      headerLeft: isEditing
        ? () => (
            <Pressable onPress={handleCancel} style={headerActionStyle}>
              <Text className="text-base text-primary text-center">Cancel</Text>
            </Pressable>
          )
        : undefined,
      headerRight: isEditing
        ? () => (
            <Pressable
              onPress={handleSave}
              disabled={isSaving}
              style={headerActionStyle}
            >
              <Text
                className={`text-base font-semibold text-center ${isSaving ? "text-hint" : "text-primary"}`}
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
              <Text className="text-base text-primary text-center">Edit</Text>
            </Pressable>
          ),
    });
  }, [navigation, isEditing, isSaving, handleCancel, handleSave]);

  const displayStatus = pendingStatus ?? job?.status ?? "active";
  const roomCount = job?.rooms.length ?? 0;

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
          <Text className="text-base text-muted-foreground">
            {error?.message ?? "Job not found."}
          </Text>
        </View>
      ) : (
        <>
          {/* Name + status row */}
          <View className="px-4 pt-5 flex-row items-start justify-between gap-3">
            <Text className="text-3xl font-bold text-foreground flex-1">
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
                          className={`text-sm font-semibold uppercase ${isSelected ? cfg.text : "text-hint"}`}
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
              <Text className="text-xs font-semibold text-hint uppercase tracking-widest mb-2">
                Rooms
              </Text>
              <View className="bg-card rounded-2xl border border-border overflow-hidden">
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
                          <Text className="text-base font-semibold text-foreground">
                            {room.name}
                          </Text>
                          <Text className="text-sm text-muted-foreground mt-0.5">
                            {count} item{count !== 1 ? "s" : ""}
                          </Text>
                        </View>
                        <Text className="text-muted-foreground text-xl leading-none">
                          ›
                        </Text>
                      </Pressable>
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

            {/* JOB-LEVEL ITEMS */}
            <View className="px-4 pt-4">
              <Text className="text-xs font-semibold text-hint uppercase tracking-widest mb-2">
                Job-Level Items
              </Text>
              <View className="bg-card rounded-2xl border border-border overflow-hidden">
                {jobLevelItems.map((item, index) => {
                  const isSaving = jobItemSavingById[item.lineItemId] ?? false;
                  return (
                    <View key={item.lineItemId}>
                      {index > 0 && <Separator />}
                      <View className="flex-row items-center px-4 py-3">
                        <Text className="flex-1 text-base text-foreground">
                          {item.itemName}
                        </Text>
                        <View className="flex-row items-center gap-1">
                          {isSaving && <ActivityIndicator size="small" />}
                          <View
                            className={`w-16 border rounded-lg bg-muted items-center px-2 py-1.5 ${
                              item.isDirty ? "border-warning" : "border-border"
                            }`}
                          >
                            <TextInput
                              style={{
                                minWidth: 32,
                                textAlign: "center",
                                fontSize: 14,
                                color: colors.foreground,
                              }}
                              value={item.quantity}
                              onChangeText={(val) =>
                                updateJobItemQuantity(item.lineItemId, val)
                              }
                              onBlur={() =>
                                saveJobItemQuantity(item.lineItemId)
                              }
                              placeholder="—"
                              placeholderTextColor={colors.mutedForeground}
                              keyboardType="numeric"
                              autoCapitalize="none"
                              autoCorrect={false}
                            />
                          </View>
                        </View>
                      </View>
                    </View>
                  );
                })}
                {jobLevelItems.length > 0 && <Separator />}
                <View className="px-4 py-3">
                  <Button
                    variant="outline"
                    size="sm"
                    className="self-start"
                    onPress={() => setJobItemsSheetVisible(true)}
                  >
                    + Add Items
                  </Button>
                </View>
              </View>
            </View>

            {/* JOB DETAILS */}
            <View className="px-4 pt-4">
              <Text className="text-xs font-semibold text-hint uppercase tracking-widest mb-2">
                Job Details
              </Text>
              <View className="bg-card rounded-2xl border border-border overflow-hidden">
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
                  onChangeText={(v) => handleFieldChange("property_address", v)}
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
              </View>
            </View>

            {/* INSURANCE */}
            <View className="px-4 pt-4">
              <Text className="text-xs font-semibold text-hint uppercase tracking-widest mb-2">
                Insurance
              </Text>
              <View className="bg-card rounded-2xl border border-border overflow-hidden">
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
              </View>
            </View>
            </Pressable>
          </ScrollView>

          <SelectItemSheet
            visible={jobItemsSheetVisible}
            title="Job-Level Items"
            items={JOB_ITEMS}
            selectedItems={selectedJobItemNames}
            onConfirm={confirmJobItemSelection}
            onClose={() => setJobItemsSheetVisible(false)}
          />
        </>
      )}
    </View>
  );
}
