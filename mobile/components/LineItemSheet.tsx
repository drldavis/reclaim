import { useCallback, useEffect, useRef, useState } from 'react';
import { Alert, TouchableOpacity, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import {
  BottomSheetBackdrop,
  BottomSheetFooter,
  BottomSheetModal,
  BottomSheetView,
} from '@gorhom/bottom-sheet';
import type { BottomSheetBackdropProps, BottomSheetFooterProps } from '@gorhom/bottom-sheet';
import { Ionicons } from '@expo/vector-icons';
import { useTheme } from '../lib/theme-context';
import { logger } from '../lib/logger';
import { unitForValue, type CatalogItem } from '../lib/catalogItems';
import type { LineItemValue, RoomViewItem } from '../lib/hooks/useRoomView';
import { Button, Checkbox, QuantityInput, Radio, Text } from './ui';

type LineItemSheetProps = {
  visible: boolean;
  item: RoomViewItem | null;
  catalogItem: CatalogItem | null;
  onSave: (lineItemId: string, value: LineItemValue) => void | Promise<void>;
  onDelete: (lineItemId: string) => void | Promise<void>;
  onClose: () => void;
};

function stepCount(count: string, delta: number): string {
  const parsed = parseInt(count, 10);
  const next = (Number.isNaN(parsed) ? 0 : parsed) + delta;
  return next <= 0 ? '' : String(next);
}

export function LineItemSheet({
  visible,
  item,
  catalogItem,
  onSave,
  onDelete,
  onClose,
}: LineItemSheetProps) {
  const ref = useRef<BottomSheetModal>(null);
  const [draft, setDraft] = useState<LineItemValue>({ count: '', booleans: {}, selections: {} });
  const [saving, setSaving] = useState(false);
  const t = useTheme();
  const { bottom } = useSafeAreaInsets();

  useEffect(() => {
    if (visible && item) {
      setDraft(item.value);
      setSaving(false);
      ref.current?.present();
    } else {
      ref.current?.dismiss();
    }
  }, [visible]); // eslint-disable-line react-hooks/exhaustive-deps

  const handleDone = useCallback(async () => {
    if (!item) return;
    setSaving(true);
    try {
      await onSave(item.lineItemId, draft);
      onClose();
    } catch (err) {
      // User-facing feedback comes from the global mutation error handler; keep
      // the sheet open so the draft isn't lost and the user can retry.
      logger.error('LineItemSheet onSave failed', err);
      setSaving(false);
    }
  }, [item, draft, onSave, onClose]);

  function toggleBoolean(name: string) {
    setDraft((prev) => ({
      ...prev,
      booleans: { ...prev.booleans, [name]: !prev.booleans[name] },
    }));
  }

  function handleDelete() {
    if (!item) return;
    Alert.alert('Remove Item', `Remove "${item.itemName}"?`, [
      { text: 'Cancel', style: 'cancel' },
      {
        text: 'Remove',
        style: 'destructive',
        onPress: async () => {
          try {
            await onDelete(item.lineItemId);
            onClose();
          } catch (err) {
            // Surfaced by the global mutation error handler; stay open so the
            // user can retry.
            logger.error('LineItemSheet onDelete failed', err);
          }
        },
      },
    ]);
  }

  function selectChoice(groupKey: string, choice: string) {
    setDraft((prev) => {
      const selections = { ...prev.selections };
      if (selections[groupKey] === choice) {
        delete selections[groupKey];
      } else {
        selections[groupKey] = choice;
      }
      return { ...prev, selections };
    });
  }

  const renderBackdrop = useCallback(
    (props: BottomSheetBackdropProps) => (
      <BottomSheetBackdrop {...props} disappearsOnIndex={-1} appearsOnIndex={0} pressBehavior="close" />
    ),
    [],
  );

  const renderFooter = useCallback(
    (props: BottomSheetFooterProps) => (
      <BottomSheetFooter {...props}>
        <View className="px-4 pt-3" style={{ paddingBottom: Math.max(bottom, 24), backgroundColor: t.card }}>
          <Button onPress={handleDone} loading={saving}>Done</Button>
        </View>
      </BottomSheetFooter>
    ),
    [bottom, handleDone, saving, t.card],
  );

  const unit = catalogItem ? unitForValue(catalogItem, draft.selections) : null;
  const booleanNames = catalogItem?.booleans ?? [];
  const selectionGroups = catalogItem?.selections ?? [];

  return (
    <BottomSheetModal
      ref={ref}
      accessible={false}
      onDismiss={onClose}
      backdropComponent={renderBackdrop}
      footerComponent={renderFooter}
      enablePanDownToClose
      keyboardBehavior="interactive"
      keyboardBlurBehavior="restore"
      backgroundStyle={{ backgroundColor: t.card }}
      handleIndicatorStyle={{ backgroundColor: t.mutedForeground }}
    >
      <BottomSheetView style={{ paddingBottom: Math.max(bottom, 24) + 72 }}>
        {/* Header */}
        <View className="flex-row items-center justify-between px-4 py-3 border-b border-border">
          <Text className="text-subhead font-bold flex-1 mr-3" numberOfLines={2}>
            {item?.itemName ?? ''}
          </Text>
          <TouchableOpacity
            onPress={handleDelete}
            accessibilityLabel="Delete Item"
            className="w-9 h-9 rounded-full bg-muted items-center justify-center"
          >
            <Ionicons name="trash-outline" size={18} color={t.destructive} />
          </TouchableOpacity>
        </View>

        {/* Count stepper */}
        <View className="flex-row items-center justify-between px-4 py-4">
          <Text className="text-body text-foreground">Quantity</Text>
          <View className="flex-row items-center gap-3">
            <TouchableOpacity
              onPress={() => setDraft((prev) => ({ ...prev, count: stepCount(prev.count, -1) }))}
              accessibilityLabel="Decrease Quantity"
              className="w-10 h-10 rounded-full bg-muted items-center justify-center"
            >
              <Ionicons name="remove" size={20} color={t.foreground} />
            </TouchableOpacity>
            <QuantityInput
              value={draft.count}
              onChangeText={(count) => setDraft((prev) => ({ ...prev, count }))}
              onBlur={() => {}}
              unit={unit}
            />
            <TouchableOpacity
              onPress={() => setDraft((prev) => ({ ...prev, count: stepCount(prev.count, 1) }))}
              accessibilityLabel="Increase Quantity"
              className="w-10 h-10 rounded-full bg-muted items-center justify-center"
            >
              <Ionicons name="add" size={20} color={t.foreground} />
            </TouchableOpacity>
          </View>
        </View>

        {/* Booleans */}
        {booleanNames.length > 0 && (
          <View className="px-4 pb-2 border-t border-border">
            {booleanNames.map((name) => (
              <Checkbox
                key={name}
                checked={draft.booleans[name] ?? false}
                onPress={() => toggleBoolean(name)}
                label={name}
                className="py-3"
              />
            ))}
          </View>
        )}

        {/* Selection groups — pick-one radio rows per group */}
        {selectionGroups.map((choices) => {
          const groupKey = choices.join('/');
          return (
            <View key={groupKey} className="px-4 pb-2 border-t border-border">
              {choices.map((choice) => (
                <Radio
                  key={choice}
                  checked={draft.selections[groupKey] === choice}
                  onPress={() => selectChoice(groupKey, choice)}
                  label={choice}
                  className="py-3"
                />
              ))}
            </View>
          );
        })}
      </BottomSheetView>
    </BottomSheetModal>
  );
}
