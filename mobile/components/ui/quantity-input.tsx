import React, { useRef } from "react";
import { InputAccessoryView, Keyboard, Platform, Pressable, View } from "react-native";
import { BottomSheetTextInput } from "@gorhom/bottom-sheet";
import { useTheme } from "../../lib/theme-context";
import { Text } from "./text";

type QuantityInputProps = {
  value: string;
  onChangeText: (val: string) => void;
  onBlur: () => void;
  isDirty?: boolean;
  unit?: string | null;
};

// iOS numeric keypad has no return key, so attach a toolbar with a Done button.
const ACCESSORY_ID = "quantity-input-done";

// Uses BottomSheetTextInput so the parent sheet's keyboard handling engages
// (a plain TextInput leaves the keyboard covering the sheet). This means
// QuantityInput can only be rendered inside a @gorhom/bottom-sheet.
export function QuantityInput({
  value,
  onChangeText,
  onBlur,
  isDirty,
  unit,
}: QuantityInputProps): React.JSX.Element {
  const colors = useTheme();
  const inputRef = useRef<React.ComponentRef<typeof BottomSheetTextInput>>(null);
  return (
    <Pressable
      onPress={() => inputRef.current?.focus()}
      accessible={false}
      className={`flex-row items-center rounded-xl px-3 py-2 gap-1.5 bg-muted ${
        isDirty ? "border border-warning" : ""
      }`}
    >
      <BottomSheetTextInput
        ref={inputRef}
        style={{
          minWidth: 32,
          textAlign: "center",
          fontSize: 14,
          color: colors.foreground,
        }}
        value={value}
        onChangeText={onChangeText}
        onBlur={onBlur}
        placeholder="—"
        placeholderTextColor={colors.mutedForeground}
        keyboardType="numeric"
        autoCapitalize="none"
        autoCorrect={false}
        inputAccessoryViewID={Platform.OS === "ios" ? ACCESSORY_ID : undefined}
      />
      {unit && value.trim() !== "" && (
        <Text className="text-footnote text-muted-foreground">{unit}</Text>
      )}
      {Platform.OS === "ios" && (
        <InputAccessoryView nativeID={ACCESSORY_ID}>
          <View
            className="flex-row justify-end border-t border-border bg-card"
            style={{ paddingHorizontal: 16, paddingVertical: 10 }}
          >
            <Pressable onPress={Keyboard.dismiss} hitSlop={8}>
              <Text className="text-body font-semibold text-primary">Done</Text>
            </Pressable>
          </View>
        </InputAccessoryView>
      )}
    </Pressable>
  );
}
