import { View } from 'react-native';
import { Text } from './text';

export type Status = 'active' | 'completed' | 'archived';

export const STATUS_CONFIG: Record<Status, { pill: string; text: string; dot: string }> = {
  active:    { pill: 'bg-warning/15 border border-warning/25', text: 'text-warning', dot: 'bg-warning' },
  completed: { pill: 'bg-success/15 border border-success/25', text: 'text-success', dot: 'bg-success' },
  archived:  { pill: 'bg-hint/15 border border-hint/25',       text: 'text-hint',    dot: 'bg-hint' },
};

export function StatusPill({ status, chevron }: { status: Status; chevron?: 'up' | 'down' }) {
  const cfg = STATUS_CONFIG[status];
  return (
    <View className={`flex-row items-center px-4 py-2 rounded-full self-start gap-1.5 ${cfg.pill}`}>
      <Text className={`text-footnote font-bold uppercase ${cfg.text}`}>{status}</Text>
      {chevron && (
        <Text className={`text-micro ${cfg.text}`}>{chevron === 'up' ? '▲' : '▼'}</Text>
      )}
    </View>
  );
}
