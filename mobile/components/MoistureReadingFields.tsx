import { Ionicons } from '@expo/vector-icons';
import { Controller, type Control, type FieldArrayWithId } from 'react-hook-form';
import { Platform, Pressable, View } from 'react-native';
import type { MoistureReadingDraft } from '../lib/moistureReadings';
import { useTheme } from '../lib/theme-context';
import { Input, NumericKeyboardAccessory, Text } from './ui';

type MoistureReadingFieldsProps = {
  control: Control<MoistureReadingDraft>;
  fields: FieldArrayWithId<MoistureReadingDraft, 'readings', 'formKey'>[];
  disabled: boolean;
  onRemove: (index: number) => void;
};

export function MoistureReadingFields({
  control,
  fields,
  disabled,
  onRemove,
}: MoistureReadingFieldsProps) {
  const colors = useTheme();

  return (
    <View className="gap-3">
      {fields.map((field, index) => {
        const percentageInputAccessoryViewID =
          `moisture-${field.formKey}-percentage-accessory`;

        return (
          <View key={field.formKey} className="rounded-2xl border border-border bg-card p-4 gap-3">
            <View className="flex-row items-center justify-between">
              <Text className="text-caption font-semibold text-foreground">
                Material {index + 1}
              </Text>
              <Pressable
                onPress={() => onRemove(index)}
                disabled={disabled}
                accessibilityRole="button"
                accessibilityLabel={`Remove material ${index + 1}`}
                className="h-9 w-9 items-center justify-center rounded-full bg-muted"
              >
                <Ionicons name="trash-outline" size={18} color={colors.destructive} />
              </Pressable>
            </View>

            <Controller
              control={control}
              name={`readings.${index}.material`}
              render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
                <Input
                  label="Material"
                  value={value}
                  onChangeText={onChange}
                  onBlur={onBlur}
                  error={error?.message}
                  disabled={disabled}
                  accessibilityLabel={`Material ${index + 1}`}
                  autoCapitalize="sentences"
                  returnKeyType="next"
                />
              )}
            />

            <Controller
              control={control}
              name={`readings.${index}.percentage`}
              render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
                <Input
                  label="Moisture percentage"
                  value={value}
                  onChangeText={onChange}
                  onBlur={onBlur}
                  error={error?.message}
                  disabled={disabled}
                  accessibilityLabel={`Percentage ${index + 1}`}
                  keyboardType="decimal-pad"
                  placeholder="Optional"
                  inputAccessoryViewID={
                    Platform.OS === 'ios' ? percentageInputAccessoryViewID : undefined
                  }
                />
              )}
            />
            <NumericKeyboardAccessory
              nativeID={percentageInputAccessoryViewID}
              accessibilityLabel={`Done editing percentage ${index + 1}`}
            />
          </View>
        );
      })}
    </View>
  );
}
