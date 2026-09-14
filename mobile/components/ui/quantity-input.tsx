import React, { useId, useRef } from "react";
import { Platform, Pressable } from "react-native";
import { BottomSheetTextInput } from "@gorhom/bottom-sheet";
import { useTheme } from "../../lib/theme-context";
import { NumericKeyboardAccessory } from "./numeric-keyboard-accessory";
import { Text } from "./text";

type QuantityInputProps = {
  value: string;
  onChangeText: (val: string) => void;
  onBlur: () => void;
  isDirty?: boolean;
  unit?: string | null;
};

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
  const inputAccessoryViewID = `quantity-${useId()}-accessory`;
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
        accessibilityLabel="Quantity"
        placeholder="—"
        placeholderTextColor={colors.mutedForeground}
        keyboardType="decimal-pad"
        autoCapitalize="none"
        autoCorrect={false}
        inputAccessoryViewID={Platform.OS === "ios" ? inputAccessoryViewID : undefined}
      />
      {unit && value.trim() !== "" && (
        <Text className="text-footnote text-muted-foreground">{unit}</Text>
      )}
      <NumericKeyboardAccessory
        nativeID={inputAccessoryViewID}
        accessibilityLabel="Done editing quantity"
      />
    </Pressable>
  );
}
