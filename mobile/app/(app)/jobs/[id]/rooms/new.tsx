import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { useState } from 'react';
import { Controller, useForm } from 'react-hook-form';
import { Alert, ScrollView, View } from 'react-native';
import { useQueryClient } from '@tanstack/react-query';
import { SelectItemSheet } from '../../../../../components/SelectItemSheet';
import { CATALOG_ITEMS } from '../../../../../lib/catalogItems';
import { useApiClient } from '../../../../../lib/api';
import { Button, Input, Text } from '../../../../../components/ui';

type NewRoomFormValues = { roomName: string };

type PatchJobResponse = { rooms: { id: string; name: string }[] };

export default function AddRoomScreen() {
  const { id: jobId } = useLocalSearchParams<{ id: string }>();
  const router = useRouter();
  const api = useApiClient();
  const queryClient = useQueryClient();

  const [selectedItems, setSelectedItems] = useState<string[]>([]);
  const [sheetVisible, setSheetVisible] = useState(false);
  const [saving, setSaving] = useState(false);

  const {
    control,
    handleSubmit,
    formState: { errors },
  } = useForm<NewRoomFormValues>({ defaultValues: { roomName: '' } });

  async function onConfirm(values: NewRoomFormValues) {
    if (!values.roomName.trim()) return;

    setSaving(true);
    try {
      const result = await api.patch<PatchJobResponse>(`/jobs/${jobId}`, {
        room: { name: values.roomName.trim() },
      });

      const newRoom = result.rooms[result.rooms.length - 1];

      await Promise.all(
        selectedItems.map((itemName) => {
          const cat = CATALOG_ITEMS.find((i) => i.name === itemName);
          const key = cat?.isJobLevel ? 'job' : newRoom.id;
          return api.post(`/jobs/${jobId}/line-items`, {
            item_name: itemName,
            quantities: { [key]: '' },
          });
        }),
      );

      await queryClient.invalidateQueries({ queryKey: ['jobs', jobId] });
      router.back();
    } catch (err) {
      Alert.alert('Error', err instanceof Error ? err.message : 'Failed to save room');
    } finally {
      setSaving(false);
    }
  }

  return (
    <View className="flex-1 bg-background p-4">
      <Stack.Screen options={{ title: 'Add Room' }} />
      <ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{ flexGrow: 1 }}>
        {/* Room name */}
        <Controller
          control={control}
          name="roomName"
          rules={{ required: 'Room name is required' }}
          render={({ field: { value, onChange, onBlur } }) => (
            <Input
              label="Room Name"
              value={value}
              onChangeText={onChange}
              onBlur={onBlur}
              error={errors.roomName?.message}
              placeholder="e.g. Kitchen, Master Bath"
              autoFocus
            />
          )}
        />

        {/* Selected items summary */}
        <Text className="text-xs font-semibold text-hint uppercase tracking-widest mt-6 mb-2">
          Items
        </Text>
        {selectedItems.length === 0 ? (
          <Text className="text-sm text-muted-foreground mb-2">No items selected</Text>
        ) : (
          selectedItems.map((name) => (
            <Text key={name} className="text-sm text-foreground mb-1">
              {'• ' + name}
            </Text>
          ))
        )}
        <Button variant="outline" onPress={() => setSheetVisible(true)} className="mt-2">
          + Add Items
        </Button>

        {/* Actions at bottom */}
        <View className="mt-auto gap-2 pt-6">
          <Button loading={saving} onPress={handleSubmit(onConfirm)}>
            Confirm
          </Button>
          <Button variant="ghost" onPress={() => router.back()}>
            Cancel
          </Button>
        </View>
      </ScrollView>

      <SelectItemSheet
        visible={sheetVisible}
        selectedItems={selectedItems}
        onToggle={(name) =>
          setSelectedItems((prev) =>
            prev.includes(name) ? prev.filter((n) => n !== name) : [...prev, name],
          )
        }
        onClose={() => setSheetVisible(false)}
      />
    </View>
  );
}
