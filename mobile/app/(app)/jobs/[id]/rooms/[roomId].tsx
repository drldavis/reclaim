import { Stack, useLocalSearchParams } from 'expo-router';
import { ActivityIndicator, FlatList, TextInput, View } from 'react-native';
import { useRoomView } from '../../../../../lib/hooks/useRoomView';
import { useTheme } from '../../../../../lib/theme-context';
import { Badge, EmptyState, Separator, Text } from '../../../../../components/ui';

export default function RoomViewScreen() {
  const params = useLocalSearchParams<{ id: string; roomId: string }>();
  const jobId = Array.isArray(params.id) ? params.id[0] : params.id;
  const roomId = Array.isArray(params.roomId) ? params.roomId[0] : params.roomId;

  const colors = useTheme();
  const { roomName, items, isLoading, updateQuantity, saveQuantity, isSavingById } =
    useRoomView(jobId ?? '', roomId ?? '');

  if (isLoading) {
    return (
      <View className="flex-1 items-center justify-center bg-background">
        <ActivityIndicator />
      </View>
    );
  }

  return (
    <View className="flex-1 bg-background">
      <Stack.Screen options={{ title: roomId === 'job' ? 'Job-Level Items' : (roomName ?? 'Room') }} />
      <FlatList
        data={items}
        keyExtractor={(item) => item.lineItemId}
        ListHeaderComponent={
          <Text className="text-xl font-bold text-foreground px-4 pt-4 pb-2">
            {roomName ?? 'Room'}
          </Text>
        }
        renderItem={({ item }) => {
          const isSaving = isSavingById[item.lineItemId] ?? false;
          return (
            <View className="flex-row items-center px-4 py-3">
              <View className="flex-1 flex-row items-center flex-wrap gap-2">
                <Text className="text-sm text-foreground flex-shrink">{item.itemName}</Text>
                {item.isJobLevel && <Badge variant="info">Job</Badge>}
              </View>
              <View className="flex-row items-center ml-2 gap-1">
                {isSaving && <ActivityIndicator size="small" />}
                <TextInput
                  className={`w-20 border rounded-lg px-2 py-2 text-sm text-center text-foreground bg-muted ${
                    item.isDirty ? 'border-warning' : 'border-border'
                  }`}
                  value={item.quantity}
                  onChangeText={(val) => updateQuantity(item.lineItemId, val)}
                  onBlur={() => saveQuantity(item.lineItemId)}
                  placeholder="—"
                  placeholderTextColor={colors.mutedForeground}
                  autoCapitalize="none"
                  autoCorrect={false}
                />
              </View>
            </View>
          );
        }}
        ItemSeparatorComponent={() => <Separator />}
        ListEmptyComponent={
          <View className="flex-1 items-center justify-center">
            <EmptyState title="No items" subtitle="No items added to this room." />
          </View>
        }
        contentContainerStyle={{ flexGrow: 1 }}
        keyboardShouldPersistTaps="handled"
      />
    </View>
  );
}
