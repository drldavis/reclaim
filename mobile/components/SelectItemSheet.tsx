import { useCallback, useEffect, useRef, useState } from 'react';
import { Keyboard, Pressable, TouchableOpacity, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import {
  BottomSheetBackdrop,
  BottomSheetFlatList,
  BottomSheetFooter,
  BottomSheetModal,
} from '@gorhom/bottom-sheet';
import type { BottomSheetBackdropProps, BottomSheetFooterProps } from '@gorhom/bottom-sheet';
import { Ionicons } from '@expo/vector-icons';
import { useTheme } from '../lib/theme-context';
import { logger } from '../lib/logger';
import { Button, Checkbox, Input, Text } from './ui';

type SelectItemSheetProps = {
  visible: boolean;
  title: string;
  items: { name: string }[];
  selectedItems: string[];
  onConfirm: (selectedNames: string[]) => void | Promise<void>;
  onClose: () => void;
};

export function SelectItemSheet({
  visible,
  title,
  items,
  selectedItems,
  onConfirm,
  onClose,
}: SelectItemSheetProps) {
  const ref = useRef<BottomSheetModal>(null);
  const [search, setSearch] = useState('');
  const [localSelected, setLocalSelected] = useState<Set<string>>(() => new Set(selectedItems));
  const [footerHeight, setFooterHeight] = useState(0);
  const isSubmittingRef = useRef(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const t = useTheme();
  const { bottom } = useSafeAreaInsets();

  useEffect(() => {
    if (visible) {
      setLocalSelected(new Set(selectedItems));
      ref.current?.present();
    } else {
      ref.current?.dismiss();
    }
  }, [visible]); // eslint-disable-line react-hooks/exhaustive-deps

  function toggleLocal(name: string) {
    setLocalSelected((prev) => {
      const next = new Set(prev);
      if (next.has(name)) next.delete(name);
      else next.add(name);
      return next;
    });
  }

  function handleItemPress(name: string) {
    toggleLocal(name);
    setSearch('');
    Keyboard.dismiss();
  }

  const handleDone = useCallback(async () => {
    if (isSubmittingRef.current) return;

    isSubmittingRef.current = true;
    setIsSubmitting(true);
    try {
      await onConfirm([...localSelected]);
    } catch (err) {
      // User-facing feedback comes from the global mutation error handler; log
      // here so the failure isn't silently swallowed by the floating promise.
      logger.error('SelectItemSheet onConfirm failed', err);
    } finally {
      isSubmittingRef.current = false;
      setIsSubmitting(false);
      onClose();
    }
  }, [localSelected, onConfirm, onClose]);

  const selectedCount = items.filter((i) => localSelected.has(i.name)).length;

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
        <View
          className="px-4 pt-3"
          style={{ paddingBottom: Math.max(bottom, 24), backgroundColor: t.card }}
          onLayout={(e) => setFooterHeight(e.nativeEvent.layout.height)}
        >
          <Button onPress={handleDone} disabled={isSubmitting}>Done</Button>
        </View>
      </BottomSheetFooter>
    ),
    [bottom, handleDone, isSubmitting, t.card],
  );

  return (
    <BottomSheetModal
      ref={ref}
      accessible={false}
      snapPoints={['75%']}
      enableDynamicSizing={false}
      onDismiss={onClose}
      backdropComponent={renderBackdrop}
      footerComponent={renderFooter}
      enablePanDownToClose
      keyboardBehavior="interactive"
      keyboardBlurBehavior="restore"
      backgroundStyle={{ backgroundColor: t.card }}
      handleIndicatorStyle={{ backgroundColor: t.mutedForeground }}
    >
      {/* Header */}
      <View className="flex-row items-center justify-between px-4 py-3 border-b border-border">
        <Text className="text-subhead font-bold">
          {title} ({selectedCount})
        </Text>
        <TouchableOpacity
          onPress={onClose}
          accessibilityLabel="Close"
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
          const isSelected = localSelected.has(item.name);
          return (
            <Pressable
              onPress={() => handleItemPress(item.name)}
              className="px-4 py-5 border-b border-border"
            >
              <Checkbox
                checked={isSelected}
                onPress={() => handleItemPress(item.name)}
                label={item.name}
              />
            </Pressable>
          );
        }}
        keyboardShouldPersistTaps="handled"
        keyboardDismissMode="on-drag"
        contentContainerStyle={{ paddingBottom: footerHeight }}
      />

    </BottomSheetModal>
  );
}
