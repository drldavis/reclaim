import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { useState } from 'react';
import { ActivityIndicator, Alert, Pressable, ScrollView, TextInput, View } from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import { useRoomView } from '../../../../../lib/hooks/useRoomView';
import { useTheme } from '../../../../../lib/theme-context';
import { ROOM_ITEMS } from '../../../../../lib/catalogItems';
import { SelectItemSheet } from '../../../../../components/SelectItemSheet';
import { FAB } from '../../../../../components/ui/fab';
import { Badge, EmptyState, Separator, Text } from '../../../../../components/ui';

function parseUnit(itemName: string): string | null {
  const match = itemName.match(/ - ([A-Z#]+)$/);
  return match ? match[1] : null;
}

export default function RoomViewScreen() {
  const params = useLocalSearchParams<{ id: string; roomId: string }>();
  const jobId = Array.isArray(params.id) ? params.id[0] : params.id;
  const roomId = Array.isArray(params.roomId) ? params.roomId[0] : params.roomId;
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
    confirmSelection,
    deleteRoom,
    isSavingById,
  } = useRoomView(jobId ?? '', roomId ?? '');

  const [sheetVisible, setSheetVisible] = useState(false);

  const isRealRoom = roomId !== 'job';
  const screenTitle = roomId === 'job' ? 'Job-Level Items' : (roomName ?? 'Room');

  function handleDeleteRoom() {
    Alert.alert(
      'Delete Room',
      `Remove "${roomName}" and all its items?`,
      [
        { text: 'Cancel', style: 'cancel' },
        {
          text: 'Delete',
          style: 'destructive',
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
      ],
    );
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
        <Text className="text-destructive text-center p-6">{error.message}</Text>
      </View>
    );
  }

  return (
    <View className="flex-1 bg-background">
      <Stack.Screen
        options={{
          title: screenTitle,
          headerRight: isRealRoom
            ? () => (
                <Pressable onPress={handleDeleteRoom} style={{ paddingHorizontal: 8, paddingVertical: 4 }}>
                  <Ionicons name="trash-outline" size={20} color={colors.foreground} />
                </Pressable>
              )
            : undefined,
        }}
      />

      <ScrollView
        contentContainerStyle={{ flexGrow: 1, paddingBottom: 100 }}
        keyboardShouldPersistTaps="handled"
      >
        {/* Line items */}
        {items.length === 0 ? (
          <View className="flex-1 items-center justify-center">
            <EmptyState title="No items" subtitle="No items added to this room." />
          </View>
        ) : (
          <View className="px-4 pt-2">
            <Text className="text-xs font-semibold text-hint uppercase tracking-widest mb-2">
              Line Items
            </Text>
            <View className="bg-card rounded-2xl border border-border overflow-hidden">
              {items.map((item, index) => {
                const isSaving = isSavingById[item.lineItemId] ?? false;
                const unit = parseUnit(item.itemName);
                return (
                  <View key={item.lineItemId}>
                    {index > 0 && <Separator />}
                    <View className="flex-row items-center px-4 py-3">
                      <View className="flex-1 flex-row items-center flex-wrap gap-2">
                        <Text className="text-base text-foreground flex-shrink">{item.itemName}</Text>
                        {item.isJobLevel && <Badge variant="info">Job</Badge>}
                      </View>
                      <View className="flex-row items-center ml-2 gap-1">
                        {isSaving && <ActivityIndicator size="small" />}
                        <View
                          className={`flex-row items-center rounded-xl px-3 py-2 gap-1.5 bg-muted ${
                            item.isDirty ? 'border border-warning' : ''
                          }`}
                        >
                          <TextInput
                            style={{
                              minWidth: 32,
                              textAlign: 'right',
                              fontSize: 14,
                              color: colors.foreground,
                            }}
                            value={item.quantity}
                            onChangeText={(val) => updateQuantity(item.lineItemId, val)}
                            onBlur={() => saveQuantity(item.lineItemId)}
                            placeholder="—"
                            placeholderTextColor={colors.mutedForeground}
                            keyboardType="numeric"
                            autoCapitalize="none"
                            autoCorrect={false}
                          />
                          {unit && item.quantity.trim() !== '' && (
                            <Text className="text-sm text-muted-foreground">{unit}</Text>
                          )}
                        </View>
                      </View>
                    </View>
                  </View>
                );
              })}
            </View>
          </View>
        )}
      </ScrollView>

      {isRealRoom && (
        <FAB label="Add Items" onPress={() => setSheetVisible(true)} />
      )}

      <SelectItemSheet
        visible={sheetVisible}
        title="Room Items"
        items={ROOM_ITEMS}
        selectedItems={selectedItemNames}
        onConfirm={confirmSelection}
        onClose={() => setSheetVisible(false)}
      />
    </View>
  );
}
