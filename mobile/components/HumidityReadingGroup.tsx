import { Controller, type Control, type FieldPath, type UseFormClearErrors } from 'react-hook-form';
import { View } from 'react-native';
import {
  HUMIDITY_READING_FIELDS,
  HUMIDITY_READING_LOCATIONS,
  type HumidityReadingDraft,
  type HumidityReadingLocation,
} from '../lib/humidityReadings';
import { ListCard, Text } from './ui';
import { HumidityReadingInput } from './HumidityReadingInput';

type HumidityReadingGroupProps = {
  location: HumidityReadingLocation;
  control: Control<HumidityReadingDraft>;
  clearErrors: UseFormClearErrors<HumidityReadingDraft>;
  disabled?: boolean;
};

export function HumidityReadingGroup({
  location,
  control,
  clearErrors,
  disabled,
}: HumidityReadingGroupProps) {
  const locationLabel = HUMIDITY_READING_LOCATIONS.find(({ key }) => key === location)?.label ?? location;

  return (
    <View className="mt-5">
      <Text className="text-subhead font-semibold text-foreground mb-2">{locationLabel}</Text>
      <ListCard>
        <View className="flex-row gap-2 p-3 items-start">
          {HUMIDITY_READING_FIELDS.map(({ key: reading, shortLabel, label }) => {
            const name = `readings.${location}.${reading}` as FieldPath<HumidityReadingDraft>;
            return (
              <Controller
                key={reading}
                control={control}
                name={name}
                render={({ field: { value, onChange, onBlur }, fieldState: { error } }) => (
                  <HumidityReadingInput
                      location={location}
                      reading={reading}
                    label={shortLabel}
                    accessibilityLabel={`${locationLabel} ${label}`}
                    value={typeof value === 'string' ? value : ''}
                    error={error?.message}
                    disabled={disabled}
                    onChangeText={(nextValue) => {
                      clearErrors(name);
                      onChange(nextValue);
                    }}
                    onBlur={onBlur}
                  />
                )}
              />
            );
          })}
        </View>
      </ListCard>
    </View>
  );
}
