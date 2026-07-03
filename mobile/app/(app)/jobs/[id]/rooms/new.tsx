import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { useEffect, useState } from 'react';
import { Alert, ScrollView, TextInput, TouchableOpacity, View } from 'react-native';
import { useQueryClient } from '@tanstack/react-query';
import { SelectItemSheet } from '../../../../../components/SelectItemSheet';
import { CATALOG_ITEMS, ROOM_ITEMS } from '../../../../../lib/catalogItems';
import { useApiClient } from '../../../../../lib/api';
import { logger } from '../../../../../lib/logger';
import { Ionicons } from '@expo/vector-icons';
import { BackButton, Button, Text } from '../../../../../components/ui';
import { useTheme } from '../../../../../lib/theme-context';

type LineItem = { name: string; quantity: string };
type PatchJobResponse = { rooms: { id: string; name: string }[] };

export default function AddRoomScreen() {
  const { id: jobId, openModal } = useLocalSearchParams<{ id: string; openModal?: string }>();
  const router = useRouter();
  const api = useApiClient();
  const queryClient = useQueryClient();
  const t = useTheme();

  const [roomName, setRoomName] = useState('');
  const [items, setItems] = useState<LineItem[]>([]);
  const [sheetVisible, setSheetVisible] = useState(false);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (openModal === 'select-items') {
      const timer = setTimeout(() => setSheetVisible(true), 300);
      return () => clearTimeout(timer);
    }
  }, [openModal]);

  function confirmSelection(selectedNames: string[]) {
    setItems((prev) => {
      const existingQtys = new Map(prev.map((i) => [i.name, i.quantity]));
      return selectedNames.map((name) => ({ name, quantity: existingQtys.get(name) ?? '' }));
    });
  }

  function updateQuantity(name: string, quantity: string) {
    setItems((prev) => prev.map((i) => (i.name === name ? { ...i, quantity } : i)));
  }

  async function onConfirm() {
    if (!roomName.trim()) {
      Alert.alert('Validation', 'Room name is required');
      return;
    }

    setSaving(true);
    try {
      const result = await api.patch<PatchJobResponse>(`/jobs/${jobId}`, {
        room: { name: roomName.trim() },
      });

      const newRoom = result.rooms[result.rooms.length - 1];

      await Promise.all(
        items.map((item) => {
          const cat = CATALOG_ITEMS.find((i) => i.name === item.name);
          const key = cat?.isJobLevel ? 'job' : newRoom.id;
          return api.post(`/jobs/${jobId}/line-items`, {
            item_name: item.name,
            item_data: { [key]: { count: item.quantity, booleans: {}, selections: {} } },
          });
        }),
      );

      await queryClient.invalidateQueries({ queryKey: ['jobs', jobId] });
      router.back();
    } catch (err) {
      logger.error('failed to save room', err);
      Alert.alert('Error', err instanceof Error ? err.message : 'Failed to save room');
    } finally {
      setSaving(false);
    }
  }

  return (
    <View className="flex-1 bg-background">
      <Stack.Screen options={{ title: 'Add Room', headerLeft: () => <BackButton to={`/jobs/${jobId}`} label="Job" /> }} />

      <ScrollView
        className="flex-1 px-4 pt-4"
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={{ paddingBottom: 16 }}
      >
        {/* ROOM section */}
        <Text className="text-micro text-hint uppercase tracking-wider mb-2">Room</Text>
        <View className="bg-card border border-border rounded-2xl overflow-hidden mb-6">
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
        </View>

        {/* LINE ITEMS section */}
        <Text className="text-micro text-hint uppercase tracking-wider mb-2">Line Items</Text>
        <View className="bg-card border border-border rounded-2xl overflow-hidden">
          {items.map((item, index) => (
            <View
              key={item.name}
              className={`flex-row items-center px-4 py-3 ${index < items.length - 1 ? 'border-b border-border' : ''}`}
            >
              <Text className="flex-1 text-body text-foreground mr-3">{item.name}</Text>
              <TextInput
                style={{
                  backgroundColor: t.muted,
                  borderRadius: 20,
                  paddingHorizontal: 12,
                  paddingVertical: 4,
                  minWidth: 60,
                  textAlign: 'right',
                  fontSize: 14,
                  color: t.foreground,
                }}
                placeholder="—"
                placeholderTextColor={t.foregroundHint}
                value={item.quantity}
                onChangeText={(v) => updateQuantity(item.name, v)}
                keyboardType="numeric"
              />
            </View>
          ))}
          <View
            className={`px-4 py-3 ${items.length > 0 ? 'border-t border-border' : ''}`}
          >
            <TouchableOpacity
              onPress={() => setSheetVisible(true)}
              style={{
                flexDirection: 'row',
                alignItems: 'center',
                alignSelf: 'flex-start',
                gap: 6,
                borderWidth: 1,
                borderColor: t.primary,
                borderRadius: 20,
                paddingHorizontal: 12,
                paddingVertical: 6,
              }}
            >
              <View
                style={{
                  width: 16,
                  height: 16,
                  borderRadius: 8,
                  borderWidth: 1.5,
                  borderColor: t.primary,
                  alignItems: 'center',
                  justifyContent: 'center',
                }}
              >
                <Ionicons name="add" size={12} color={t.primary} />
              </View>
              <Text style={{ color: t.primary, fontSize: 14, fontWeight: '600' }}>
                {items.length > 0 ? `Edit Items (${items.length})` : 'Add Items'}
              </Text>
            </TouchableOpacity>
          </View>
        </View>
      </ScrollView>

      {/* Actions */}
      <View className="flex-row gap-3 px-4 pt-3 pb-8">
        <TouchableOpacity
          onPress={() => router.back()}
          className="flex-1 items-center justify-center py-3 rounded-xl"
          style={{ backgroundColor: t.muted }}
        >
          <Text className="text-body text-foreground font-semibold">Cancel</Text>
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
