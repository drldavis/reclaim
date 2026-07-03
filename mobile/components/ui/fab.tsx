import { TouchableOpacity, View } from 'react-native';
import { Text } from './text';

type FABProps = {
  onPress: () => void;
  label?: string;
  className?: string;
};

export function FAB({ onPress, label, className }: FABProps) {
  return (
    <View className={`absolute bottom-6 right-6 ${className ?? ''}`}>
      <TouchableOpacity
        onPress={onPress}
        activeOpacity={0.85}
        className={`bg-primary rounded-full shadow-lg items-center justify-center flex-row gap-1 ${
          label ? 'px-5 py-3.5' : 'w-14 h-14'
        }`}
      >
        <Text className="text-primary-foreground font-bold text-title leading-none">+</Text>
        {label ? (
          <Text className="text-primary-foreground font-semibold text-body">{label}</Text>
        ) : null}
      </TouchableOpacity>
    </View>
  );
}
