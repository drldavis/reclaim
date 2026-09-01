import { Ionicons } from '@expo/vector-icons';
import { useState } from 'react';
import { Pressable, View } from 'react-native';
import { WATER_CATEGORIES, type WaterCategory } from '../lib/jobWaterCategory';
import { useTheme } from '../lib/theme-context';
import { Text } from './ui';

type WaterCategorySelectorProps = {
  value: WaterCategory | null;
  onSelect: (value: WaterCategory | null) => Promise<unknown>;
};

export function WaterCategorySelector({ value, onSelect }: WaterCategorySelectorProps) {
  const colors = useTheme();
  const [isOpen, setIsOpen] = useState(false);
  const [pendingCategory, setPendingCategory] = useState<WaterCategory | null>();
  const [error, setError] = useState<string | null>(null);
  const isSaving = pendingCategory !== undefined;
  const displayedCategory = isSaving ? pendingCategory : value;
  const displayedLabel =
    WATER_CATEGORIES.find(({ value: category }) => category === displayedCategory)?.label ??
    'Not set';

  const selectCategory = async (category: WaterCategory | null) => {
    setIsOpen(false);
    if (isSaving || category === displayedCategory) return;
    setError(null);
    setPendingCategory(category);

    try {
      await onSelect(category);
      setPendingCategory(undefined);
    } catch {
      setPendingCategory(undefined);
      setError('Water category could not be saved. Please try again.');
    }
  };

  return (
    <View className="px-4 pt-4">
      <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-3">
        Water Category
      </Text>
      <View className="relative z-50">
        <Pressable
          onPress={() => setIsOpen((open) => !open)}
          disabled={isSaving}
          accessibilityRole="button"
          accessibilityLabel={`Water category ${displayedLabel}`}
          accessibilityState={{ expanded: isOpen, disabled: isSaving }}
          className={`min-h-14 flex-row items-center rounded-xl border bg-muted px-4 ${
            isOpen ? 'border-primary' : 'border-border'
          } ${isSaving ? 'opacity-50' : ''}`}
        >
          <Text className="text-body text-foreground flex-1">{displayedLabel}</Text>
          <Ionicons
            name={isOpen ? 'chevron-up' : 'chevron-down'}
            size={24}
            color={colors.mutedForeground}
          />
        </Pressable>
        {isOpen ? (
          <View
            className="absolute left-0 right-0 z-50 overflow-hidden rounded-xl border border-border bg-card"
            style={{ top: 64 }}
          >
            {WATER_CATEGORIES.map(({ value: category, label }, index) => {
              const isSelected = displayedCategory === category;
              return (
                <Pressable
                  key={category ?? 'not-set'}
                  onPress={() => void selectCategory(category)}
                  disabled={isSaving}
                  accessibilityRole="radio"
                  accessibilityLabel={`Select water category ${label}`}
                  accessibilityState={{ checked: isSelected, disabled: isSaving }}
                  className={`min-h-14 flex-row items-center px-4 ${
                    index > 0 ? 'border-t border-border' : ''
                  } ${isSelected ? 'bg-muted/50' : ''} ${isSaving ? 'opacity-50' : ''}`}
                >
                  <Text
                    className={`text-body flex-1 ${
                      isSelected ? 'font-semibold text-primary' : 'text-foreground'
                    }`}
                  >
                    {label}
                  </Text>
                  {isSelected ? <Text className="text-body text-primary">✓</Text> : null}
                </Pressable>
              );
            })}
          </View>
        ) : null}
      </View>
      {error ? (
        <Text accessibilityRole="alert" className="text-caption text-destructive mt-2">
          {error}
        </Text>
      ) : null}
    </View>
  );
}
