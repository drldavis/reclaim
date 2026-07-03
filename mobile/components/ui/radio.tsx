import { TouchableOpacity, View } from 'react-native';
import { Text } from './text';

type RadioProps = {
  checked: boolean;
  onPress: () => void;
  label?: string;
  className?: string;
};

export function Radio({ checked, onPress, label, className }: RadioProps) {
  return (
    <TouchableOpacity
      onPress={onPress}
      activeOpacity={0.7}
      className={`flex-row items-center gap-3 ${className ?? ''}`}
    >
      <View
        className={`w-6 h-6 rounded-full border-2 items-center justify-center ${
          checked ? 'border-primary' : 'bg-background border-border'
        }`}
      >
        {checked ? <View className="w-3 h-3 rounded-full bg-primary" /> : null}
      </View>
      {label ? (
        <Text className="flex-1 text-body text-foreground">{label}</Text>
      ) : null}
    </TouchableOpacity>
  );
}
