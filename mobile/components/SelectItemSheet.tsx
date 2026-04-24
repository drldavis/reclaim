import { useState } from 'react';
import { FlatList, Modal, SafeAreaView, View } from 'react-native';
import { dark } from '../lib/colors';
import { CATALOG_ITEMS } from '../lib/catalogItems';
import { Button, Checkbox, Input, Text } from './ui';

type SelectItemSheetProps = {
  visible: boolean;
  selectedItems: string[];
  onToggle: (itemName: string) => void;
  onClose: () => void;
};

const ROOM_ITEMS = CATALOG_ITEMS.filter((i) => !i.isJobLevel);
const JOB_ITEMS = CATALOG_ITEMS.filter((i) => i.isJobLevel);

type Row =
  | { type: 'header'; label: string }
  | { type: 'item'; item: { name: string; isJobLevel: boolean } };

export function SelectItemSheet({
  visible,
  selectedItems,
  onToggle,
  onClose,
}: SelectItemSheetProps) {
  const [search, setSearch] = useState('');

  const selectedSet = new Set(selectedItems);

  const filteredRoom = search
    ? ROOM_ITEMS.filter((i) => i.name.toLowerCase().includes(search.toLowerCase()))
    : ROOM_ITEMS;

  const filteredJob = search
    ? JOB_ITEMS.filter((i) => i.name.toLowerCase().includes(search.toLowerCase()))
    : JOB_ITEMS;

  const sections: Row[] = [
    ...(filteredRoom.length > 0
      ? [{ type: 'header' as const, label: 'Room Items' }, ...filteredRoom.map((i) => ({ type: 'item' as const, item: i }))]
      : []),
    ...(filteredJob.length > 0
      ? [{ type: 'header' as const, label: 'Job-Level Items' }, ...filteredJob.map((i) => ({ type: 'item' as const, item: i }))]
      : []),
  ];

  return (
    <Modal visible={visible} animationType="slide" presentationStyle="pageSheet">
      <SafeAreaView className="flex-1 bg-background">
        {/* Header */}
        <View className="flex-row items-center justify-between px-4 py-3 border-b border-border bg-background">
          <Text className="text-h2 font-semibold">Select Items</Text>
          <Button variant="ghost" onPress={onClose}>Done</Button>
        </View>

        {/* Search */}
        <View className="bg-background px-3 py-2">
          <Input
            value={search}
            onChangeText={setSearch}
            placeholder="Search items…"
            autoCapitalize="none"
            clearButtonMode="while-editing"
          />
        </View>

        {/* List */}
        <FlatList
          data={sections}
          keyExtractor={(row) =>
            row.type === 'header' ? `header-${row.label}` : row.item.name
          }
          renderItem={({ item: row }) => {
            if (row.type === 'header') {
              return (
                <Text className="text-micro font-semibold text-hint uppercase tracking-wider px-4 pt-3 pb-1.5 bg-muted">
                  {row.label}
                </Text>
              );
            }
            const isSelected = selectedSet.has(row.item.name);
            return (
              <View className="px-4 py-3 border-b border-border bg-background">
                <Checkbox
                  checked={isSelected}
                  onPress={() => onToggle(row.item.name)}
                  label={row.item.name}
                />
              </View>
            );
          }}
          style={{ backgroundColor: dark.background }}
          contentContainerStyle={{ flexGrow: 1, backgroundColor: dark.background }}
          keyboardShouldPersistTaps="handled"
        />
      </SafeAreaView>
    </Modal>
  );
}
