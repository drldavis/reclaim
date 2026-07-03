import React, { useRef } from "react";
import { Pressable, TextInput } from "react-native";
import { useTheme } from "../../lib/theme-context";
import { Text } from "./text";

type QuantityInputProps = {
  value: string;
  onChangeText: (val: string) => void;
  onBlur: () => void;
  isDirty?: boolean;
  unit?: string | null;
};

export function QuantityInput({
  value,
  onChangeText,
  onBlur,
  isDirty,
  unit,
}: QuantityInputProps): React.JSX.Element {
  const colors = useTheme();
  const inputRef = useRef<TextInput>(null);
  return (
    <Pressable
      onPress={() => inputRef.current?.focus()}
      className={`flex-row items-center rounded-xl px-3 py-2 gap-1.5 bg-muted ${
        isDirty ? "border border-warning" : ""
      }`}
    >
      <TextInput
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
      />
      {unit && value.trim() !== "" && (
        <Text className="text-footnote text-muted-foreground">{unit}</Text>
      )}
    </Pressable>
  );
}
