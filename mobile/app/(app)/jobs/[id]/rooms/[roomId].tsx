import { Stack, useLocalSearchParams, useRouter } from "expo-router";
import { useState } from "react";
import {
  ActivityIndicator,
  Alert,
  Keyboard,
  Pressable,
  ScrollView,
  View,
} from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { SwipeableJobRow } from "../../../../../components/SwipeableJobRow";
import { useRoomView } from "../../../../../lib/hooks/useRoomView";
import { useTheme } from "../../../../../lib/theme-context";
import { ROOM_ITEMS } from "../../../../../lib/catalogItems";
import { SelectItemSheet } from "../../../../../components/SelectItemSheet";
import { FAB } from "../../../../../components/ui/fab";
import {
  BackButton,
  Badge,
  EmptyState,
  QuantityInput,
  Separator,
  Text,
} from "../../../../../components/ui";

function parseUnit(itemName: string): string | null {
  const match = itemName.match(/ - ([A-Z#]+)$/);
  return match ? match[1] : null;
}

export default function RoomViewScreen() {
  const params = useLocalSearchParams<{ id: string; roomId: string }>();
  const jobId = Array.isArray(params.id) ? params.id[0] : params.id;
  const roomId = Array.isArray(params.roomId)
    ? params.roomId[0]
    : params.roomId;
  const router = useRouter();
  const colors = useTheme();

  const {
    roomName,
    items,
    selectedItemNames,
    isLoading,
    error,
    updateQuantity,
    saveQuantity,
    addItem,
    removeItem,
    deleteRoom,
    isSavingById,
  } = useRoomView(jobId ?? "", roomId ?? "");

  const [sheetVisible, setSheetVisible] = useState(false);

  function handleDeleteRoom() {
    Alert.alert("Delete Room", `Remove "${roomName}" and all its items?`, [
      { text: "Cancel", style: "cancel" },
      {
        text: "Delete",
        style: "destructive",
        onPress: async () => {
          try {
            await deleteRoom();
            router.back();
          } catch {
            // deleteRoom is a TanStack mutation — failures are surfaced and
            // logged by the global mutation error handler. Swallow here so we
            // stay on the screen instead of navigating back.
          }
        },
      },
    ]);
  }

  if (isLoading) {
    return (
      <View className="flex-1 items-center justify-center bg-background">
        <ActivityIndicator />
      </View>
    );
  }

  if (error) {
    return (
      <View className="flex-1 items-center justify-center bg-background">
        <Text className="text-destructive text-center p-6">
          {error.message}
        </Text>
      </View>
    );
  }

  return (
    <View className="flex-1 bg-background">
      <Stack.Screen
        options={{
          title: roomName ?? "Room",
          headerLeft: () => <BackButton to={`/jobs/${jobId}`} label="Job" />,
          headerRight: () => (
            <Pressable
              onPress={handleDeleteRoom}
              style={{ paddingHorizontal: 8, paddingVertical: 4 }}
            >
              <Ionicons
                name="trash-outline"
                size={20}
                color={colors.foreground}
              />
            </Pressable>
          ),
        }}
      />

      <ScrollView
        contentContainerStyle={{ flexGrow: 1, paddingBottom: 100 }}
        keyboardShouldPersistTaps="handled"
        keyboardDismissMode="on-drag"
      >
        <Pressable onPress={() => Keyboard.dismiss()} style={{ flex: 1 }}>
          {/* Line items */}
          {items.length === 0 ? (
            <View className="flex-1 items-center justify-center">
              <EmptyState
                title="No items"
                subtitle="No items added to this room."
              />
            </View>
          ) : (
            <View className="px-4 pt-2">
              <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-2">
                Line Items
              </Text>
              <View className="bg-card rounded-2xl border border-border overflow-hidden">
                {items.map((item, index) => {
                  const isSaving = isSavingById[item.lineItemId] ?? false;
                  const unit = parseUnit(item.itemName);
                  return (
                    <View key={item.lineItemId}>
                      {index > 0 && <Separator />}
                      <SwipeableJobRow
                        title={item.itemName}
                        trailing={
                          <View className="flex-row items-center gap-1">
                            {isSaving && <ActivityIndicator size="small" />}
                            <QuantityInput
                              value={item.quantity}
                              onChangeText={(val) =>
                                updateQuantity(item.lineItemId, val)
                              }
                              onBlur={() => saveQuantity(item.lineItemId)}
                              isDirty={item.isDirty}
                              unit={unit}
                            />
                          </View>
                        }
                        onDeletePress={() => removeItem(item.lineItemId)}
                      />
                    </View>
                  );
                })}
              </View>
            </View>
          )}
        </Pressable>
      </ScrollView>

      <FAB label="Add Items" onPress={() => setSheetVisible(true)} />

      <SelectItemSheet
        visible={sheetVisible}
        title="Room Items"
        items={ROOM_ITEMS.filter(
          (item) => !selectedItemNames.includes(item.name),
        )}
        selectedItems={[]}
        onConfirm={async (names) => {
          await Promise.all(names.map((name) => addItem(name)));
        }}
        onClose={() => setSheetVisible(false)}
      />
    </View>
  );
}
