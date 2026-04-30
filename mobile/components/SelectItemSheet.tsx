import { useCallback, useEffect, useRef, useState } from 'react';
import { TouchableOpacity, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import {
  BottomSheetBackdrop,
  BottomSheetFlatList,
  BottomSheetFooter,
  BottomSheetModal,
} from '@gorhom/bottom-sheet';
import type { BottomSheetBackdropProps, BottomSheetFooterProps } from '@gorhom/bottom-sheet';
import { Ionicons } from '@expo/vector-icons';
import { dark } from '../lib/colors';
import { useTheme } from '../lib/theme-context';
import { Button, Checkbox, Input, Text } from './ui';

type SelectItemSheetProps = {
  visible: boolean;
  title: string;
  items: { name: string }[];
  selectedItems: string[];
  onToggle: (itemName: string) => void;
  onClose: () => void;
};

export function SelectItemSheet({
  visible,
  title,
  items,
  selectedItems,
  onToggle,
  onClose,
}: SelectItemSheetProps) {
  const ref = useRef<BottomSheetModal>(null);
  const [search, setSearch] = useState('');
  const t = useTheme();
  const { bottom } = useSafeAreaInsets();

  useEffect(() => {
    if (visible) {
      ref.current?.present();
    } else {
      ref.current?.dismiss();
    }
  }, [visible]);

  const selectedSet = new Set(selectedItems);
  const selectedCount = items.filter((i) => selectedSet.has(i.name)).length;

  const filtered = search
    ? items.filter((i) => i.name.toLowerCase().includes(search.toLowerCase()))
    : items;

  const renderBackdrop = useCallback(
    (props: BottomSheetBackdropProps) => (
      <BottomSheetBackdrop {...props} disappearsOnIndex={-1} appearsOnIndex={0} pressBehavior="close" />
    ),
    [],
  );

  const renderFooter = useCallback(
    (props: BottomSheetFooterProps) => (
      <BottomSheetFooter {...props}>
        <View className="px-4 pt-3" style={{ paddingBottom: Math.max(bottom, 24), backgroundColor: dark.card }}>
          <Button onPress={onClose}>Done</Button>
        </View>
      </BottomSheetFooter>
    ),
    [bottom, onClose],
  );

  return (
    <BottomSheetModal
      ref={ref}
      snapPoints={['75%']}
      onDismiss={onClose}
      backdropComponent={renderBackdrop}
      footerComponent={renderFooter}
      enablePanDownToClose
      keyboardBehavior="interactive"
      keyboardBlurBehavior="restore"
      backgroundStyle={{ backgroundColor: dark.card }}
      handleIndicatorStyle={{ backgroundColor: dark.mutedForeground }}
    >
      {/* Header */}
      <View className="flex-row items-center justify-between px-4 py-3 border-b border-border">
        <Text className="text-h2 font-bold">
          {title} ({selectedCount})
        </Text>
        <TouchableOpacity
          onPress={onClose}
          className="w-9 h-9 rounded-full bg-muted items-center justify-center"
        >
          <Ionicons name="close" size={18} color={t.foreground} />
        </TouchableOpacity>
      </View>

      {/* Search */}
      <View className="px-4 py-3">
        <Input
          value={search}
          onChangeText={setSearch}
          placeholder="Search..."
          autoCapitalize="none"
          clearButtonMode="while-editing"
          style={{ borderRadius: 999 }}
        />
      </View>

      {/* List */}
      <BottomSheetFlatList
        data={filtered}
        keyExtractor={(item) => item.name}
        renderItem={({ item }) => {
          const isSelected = selectedSet.has(item.name);
          return (
            <View className="px-4 py-5 border-b border-border">
              <Checkbox
                checked={isSelected}
                onPress={() => onToggle(item.name)}
                label={item.name}
              />
            </View>
          );
        }}
        keyboardShouldPersistTaps="handled"
      />

    </BottomSheetModal>
  );
}
