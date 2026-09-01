import { useState, forwardRef, type ReactNode } from "react";
import { TextInput, TextInputProps, View } from "react-native";
import { cn } from "../../lib/cn";
import { useTheme } from "../../lib/theme-context";
import { Text } from "./text";

type InputProps = TextInputProps & {
  label?: string;
  error?: string;
  disabled?: boolean;
  required?: boolean;
  trailingAccessory?: ReactNode;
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
    trailingAccessory,
    ...props
  }: InputProps,
  ref,
) {
  const t = useTheme();
  const [focused, setFocused] = useState(false);

  const isEditable = !disabled && editable !== false;
  const accessibilityLabel = props.accessibilityLabel ?? label;
  const input = (
    <TextInput
      className={cn(
        "border rounded-xl px-3 py-3 text-body text-foreground bg-muted",
        error ? "border-destructive" : focused ? "border-primary" : "border-border",
        disabled && "cursor-not-allowed",
        trailingAccessory ? "pr-14" : null,
        className,
      )}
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
      accessibilityLabel={
        accessibilityLabel && error
          ? `${accessibilityLabel}. ${error}`
          : accessibilityLabel
      }
    />
  );

  return (
    <View className={`gap-1 ${disabled ? "opacity-40" : ""}`}>
      {label ? (
        <Text className="text-micro text-hint">
          {label}
          {required && <Text className="text-destructive"> *</Text>}
        </Text>
      ) : null}
      {/*
        The wrapper renders unconditionally even with no accessory. Swapping
        between <View><TextInput/></View> and a bare <TextInput/> changes the
        element type at this position, and React reconciles unkeyed children by
        index and type — so the flip destroys and recreates the native input,
        dropping focus and the keyboard the moment an accessory appears. The
        search field's clear button appears on the first keystroke, which made
        that a one-character-then-blur bug.
      */}
      <View className="relative">
        {input}
        {trailingAccessory ? (
          <View className="absolute right-0 top-0 bottom-0 justify-center">
            {trailingAccessory}
          </View>
        ) : null}
      </View>
      {error ? (
        <Text
          accessible
          accessibilityRole="alert"
          accessibilityLabel={error}
          className="text-caption text-destructive"
        >
          {error}
        </Text>
      ) : null}
    </View>
  );
});
