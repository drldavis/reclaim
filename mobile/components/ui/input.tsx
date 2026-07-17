import { useState, forwardRef } from "react";
import { TextInput, TextInputProps, View } from "react-native";
import { useTheme } from "../../lib/theme-context";
import { Text } from "./text";

type InputProps = TextInputProps & {
  label?: string;
  error?: string;
  disabled?: boolean;
  required?: boolean;
};

export const Input = forwardRef<TextInput, InputProps>(function Input(
  {
    label,
    error,
    disabled,
    required,
    editable,
    className,
    style,
    onFocus,
    onBlur,
    ...props
  }: InputProps,
  ref,
) {
  const t = useTheme();
  const [focused, setFocused] = useState(false);

  const isEditable = !disabled && editable !== false;

  return (
    <View className={`gap-1 ${disabled ? "opacity-40" : ""}`}>
      {label ? (
        <Text className="text-micro text-hint">
          {label}
          {required && <Text className="text-destructive"> *</Text>}
        </Text>
      ) : null}
      <TextInput
        className={`border rounded-xl px-3 py-3 text-body text-foreground bg-muted ${
          error
            ? "border-destructive"
            : focused
              ? "border-primary"
              : "border-border"
        } ${disabled ? "cursor-not-allowed" : ""} ${className ?? ""}`}
        style={style}
        placeholderTextColor={t.foregroundHint}
        onFocus={(e) => {
          setFocused(true);
          onFocus?.(e);
        }}
        onBlur={(e) => {
          setFocused(false);
          onBlur?.(e);
        }}
        editable={isEditable}
        ref={ref}
        {...props}
        accessibilityLabel={props.accessibilityLabel ?? label}
      />
      {error ? (
        <Text className="text-caption text-destructive">{error}</Text>
      ) : null}
    </View>
  );
});
