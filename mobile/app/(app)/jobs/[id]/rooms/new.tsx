import { Stack, useLocalSearchParams, useRouter } from "expo-router";
import { useEffect, useState } from "react";
import {
  Alert,
  ScrollView,
  TextInput,
  TouchableOpacity,
  View,
} from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { SelectItemSheet } from "../../../../../components/SelectItemSheet";
import { CATALOG_ITEMS, ROOM_ITEMS } from "../../../../../lib/catalogItems";
import { useApiClient } from "../../../../../lib/api";
import {
  upsertLineItemValue,
  type LineItem as ServerLineItem,
} from "../../../../../lib/hooks/useRoomView";
import { logger } from "../../../../../lib/logger";
import { BackButton, Button, ListCard, Text } from "../../../../../components/ui";
import { useTheme } from "../../../../../lib/theme-context";

type LineItem = { name: string; quantity: string };
type PatchJobResponse = { rooms: { id: string; name: string }[] };

export default function AddRoomScreen() {
  const { id: jobId, openModal } = useLocalSearchParams<{
    id: string;
    openModal?: string;
  }>();
  const router = useRouter();
  const api = useApiClient();
  const queryClient = useQueryClient();
  const t = useTheme();

  const [roomName, setRoomName] = useState("");
  const [items, setItems] = useState<LineItem[]>([]);
  const [sheetVisible, setSheetVisible] = useState(false);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (openModal === "select-items") {
      const timer = setTimeout(() => setSheetVisible(true), 300);
      return () => clearTimeout(timer);
    }
  }, [openModal]);

  function confirmSelection(selectedNames: string[]) {
    setItems((prev) => {
      const existingQtys = new Map(prev.map((i) => [i.name, i.quantity]));
      return selectedNames.map((name) => ({
        name,
        quantity: existingQtys.get(name) ?? "",
      }));
    });
  }

  function updateQuantity(name: string, quantity: string) {
    setItems((prev) =>
      prev.map((i) => (i.name === name ? { ...i, quantity } : i)),
    );
  }

  async function onConfirm() {
    if (!roomName.trim()) {
      Alert.alert("Validation", "Room name is required");
      return;
    }

    setSaving(true);
    try {
      const result = await api.patch<PatchJobResponse>(`/jobs/${jobId}`, {
        room: { name: roomName.trim() },
      });

      const newRoom = result.rooms[result.rooms.length - 1];

      const existingItems = await api.get<ServerLineItem[]>(
        `/jobs/${jobId}/line-items`,
      );

      await Promise.all(
        items.map((item) => {
          const cat = CATALOG_ITEMS.find((i) => i.name === item.name);
          const key = cat?.isJobLevel ? "job" : newRoom.id;
          return upsertLineItemValue(
            api,
            jobId,
            existingItems,
            item.name,
            key,
            {
              count: item.quantity,
              booleans: {},
              selections: {},
            },
          );
        }),
      );

      await queryClient.invalidateQueries({ queryKey: ["jobs", jobId] });
      router.back();
    } catch (err) {
      logger.error("failed to save room", err);
      Alert.alert(
        "Error",
        err instanceof Error ? err.message : "Failed to save room",
      );
    } finally {
      setSaving(false);
    }
  }

  return (
    <View className="flex-1 bg-background">
      <Stack.Screen
        options={{
          title: "Add Room",
          headerLeft: () => <BackButton to={`/jobs/${jobId}`} label="Job" />,
        }}
      />

      <ScrollView
        className="flex-1 px-4 pt-4"
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={{ paddingBottom: 16 }}
      >
        {/* ROOM section */}
        <Text className="text-micro text-hint uppercase tracking-wider mb-2">
          Room
        </Text>
        <ListCard className="mb-6">
          <View className="flex-row items-center px-4 py-3">
            <Text className="text-body text-muted-foreground w-16">Name</Text>
            <TextInput
              style={{ flex: 1, fontSize: 16, color: t.foreground }}
              placeholder="e.g. Kitchen, Master Bath"
              placeholderTextColor={t.foregroundHint}
              value={roomName}
              onChangeText={setRoomName}
              autoFocus
            />
          </View>
        </ListCard>

        {/* LINE ITEMS section */}
        <Text className="text-micro text-hint uppercase tracking-wider mb-2">
          Line Items
        </Text>
        {items.length > 0 && (
          <ListCard>
            {items.map((item, index) => (
              <View
                key={item.name}
                className={`flex-row items-center px-4 py-3 ${index < items.length - 1 ? "border-b border-border" : ""}`}
              >
                <Text className="flex-1 text-body text-foreground mr-3">
                  {item.name}
                </Text>
                {/* Should a user be able to edit item details at this point? I lean towards no.

              <TextInput
                style={{
                  backgroundColor: t.muted,
                  borderRadius: 20,
                  paddingHorizontal: 12,
                  paddingVertical: 4,
                  minWidth: 60,
                  textAlign: "right",
                  fontSize: 14,
                  color: t.foreground,
                }}
                placeholder="—"
                placeholderTextColor={t.foregroundHint}
                value={item.quantity}
                onChangeText={(v) => updateQuantity(item.name, v)}
                keyboardType="numeric"
              /> */}
              </View>
            ))}
          </ListCard>
        )}
        <View className="py-3">
          <Button
            variant="outline"
            size="sm"
            className="self-start"
            onPress={() => setSheetVisible(true)}
          >
            + Add Items
          </Button>
        </View>
      </ScrollView>

      {/* Actions */}
      <View className="flex-row gap-3 px-4 pt-3 pb-8">
        <TouchableOpacity
          onPress={() => router.back()}
          className="flex-1 items-center justify-center py-3 rounded-xl"
          style={{ backgroundColor: t.muted }}
        >
          <Text className="text-body text-foreground font-semibold">
            Cancel
          </Text>
        </TouchableOpacity>
        <Button className="flex-[2]" loading={saving} onPress={onConfirm}>
          Create Room
        </Button>
      </View>

      <SelectItemSheet
        visible={sheetVisible}
        title="Room Items"
        items={ROOM_ITEMS}
        selectedItems={items.map((i) => i.name)}
        onConfirm={confirmSelection}
        onClose={() => setSheetVisible(false)}
      />
    </View>
  );
}
