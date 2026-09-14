import { InputAccessoryView, Keyboard, Platform, Pressable, View } from 'react-native';
import { Text } from './text';

type NumericKeyboardAccessoryProps = {
  nativeID: string;
  accessibilityLabel: string;
};

export function NumericKeyboardAccessory({
  nativeID,
  accessibilityLabel,
}: NumericKeyboardAccessoryProps) {
  if (Platform.OS !== 'ios') return null;

  return (
    <InputAccessoryView nativeID={nativeID}>
      <View className="flex-row justify-end border-t border-border bg-card px-4 py-2.5">
        <Pressable
          onPress={Keyboard.dismiss}
          hitSlop={8}
          accessibilityRole="button"
          accessibilityLabel={accessibilityLabel}
        >
          <Text className="text-body font-semibold text-primary">Done</Text>
        </Pressable>
      </View>
    </InputAccessoryView>
  );
}
