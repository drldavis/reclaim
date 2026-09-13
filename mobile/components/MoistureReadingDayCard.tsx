import { View } from 'react-native';
import { formatShortDate } from '../lib/dates';
import type { MoistureReading, MoistureReadingDay } from '../lib/moistureReadings';
import { ListCard, ListItem, Separator, Text } from './ui';

type MoistureReadingDayCardProps = {
  day: MoistureReadingDay;
  onSelectReading: (reading: MoistureReading, position: number) => void;
};

export function MoistureReadingDayCard({
  day,
  onSelectReading,
}: MoistureReadingDayCardProps) {
  const dateLabel = formatShortDate(day.logged_date);

  return (
    <View>
      <Text className="text-body font-semibold text-foreground mb-2">{dateLabel}</Text>
      <ListCard>
        {day.readings.map((reading, index) => (
          <View key={reading.id}>
            {index > 0 ? <Separator /> : null}
            <ListItem
              title={reading.material}
              trailing={
                <Text className="text-footnote text-muted-foreground">
                  {reading.percentage === null ? '—' : `${reading.percentage}%`}
                </Text>
              }
              onPress={() => onSelectReading(reading, index + 1)}
              accessibilityLabel={`${dateLabel} moisture reading ${index + 1}. ${reading.material}. ${
                reading.percentage === null ? 'No percentage' : `${reading.percentage} percent`
              }`}
              className="bg-card"
            />
          </View>
        ))}
      </ListCard>
    </View>
  );
}
