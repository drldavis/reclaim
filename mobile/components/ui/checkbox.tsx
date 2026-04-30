import { TouchableOpacity, View } from 'react-native';
import { Text } from './text';

type CheckboxProps = {
  checked: boolean;
  onPress: () => void;
  label?: string;
  className?: string;
};

export function Checkbox({ checked, onPress, label, className }: CheckboxProps) {
  return (
    <TouchableOpacity
      onPress={onPress}
      activeOpacity={0.7}
      className={`flex-row items-center gap-3 ${className ?? ''}`}
    >
      <View
        className={`w-6 h-6 rounded border-2 items-center justify-center ${
          checked ? 'bg-primary border-primary' : 'bg-background border-border'
        }`}
      >
        {checked ? (
          <Text className="text-primary-foreground text-micro font-bold leading-none">✓</Text>
        ) : null}
      </View>
      {label ? (
        <Text className="flex-1 text-base text-foreground">{label}</Text>
      ) : null}
    </TouchableOpacity>
  );
}
