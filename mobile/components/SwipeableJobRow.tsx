import React, { useMemo } from "react";
import { View, TouchableOpacity } from "react-native";
import { Gesture, GestureDetector } from "react-native-gesture-handler";
import Animated, {
  useSharedValue,
  useAnimatedStyle,
  withSpring,
} from "react-native-reanimated";
import { ListItem } from "./ui/list-item";
import { Text } from "./ui/text";

const DELETE_WIDTH = 80;
const SWIPE_THRESHOLD = DELETE_WIDTH / 2;

type SwipeableJobRowProps = {
  title: React.ReactNode;
  subtitle?: string;
  trailing?: React.ReactNode;
  onPress?: () => void;
  onDeletePress: () => void;
};

export function SwipeableJobRow({
  title,
  subtitle,
  trailing,
  onPress,
  onDeletePress,
}: SwipeableJobRowProps) {
  const translateX = useSharedValue(0);

  const pan = useMemo(
    () =>
      Gesture.Pan()
        .activeOffsetX([-10, 10])
        .failOffsetY([-5, 5])
        .onUpdate((e) => {
          "worklet";
          const clamped = Math.min(0, Math.max(-DELETE_WIDTH, e.translationX));
          translateX.value = clamped;
        })
        .onEnd(() => {
          "worklet";
          if (translateX.value < -SWIPE_THRESHOLD) {
            translateX.value = withSpring(-DELETE_WIDTH);
          } else {
            translateX.value = withSpring(0);
          }
        }),
    [translateX],
  );

  const animatedStyle = useAnimatedStyle(() => ({
    transform: [{ translateX: translateX.value }],
  }));

  return (
    <View className="overflow-hidden">
      {/* Delete button behind the row */}
      <View className="absolute right-0 top-0 bottom-0 w-20 bg-destructive items-center justify-center">
        <TouchableOpacity
          onPress={onDeletePress}
          className="flex-1 w-full items-center justify-center"
        >
          <Text className="text-destructive-foreground font-semibold text-caption">
            Delete
          </Text>
        </TouchableOpacity>
      </View>
      {/* Swipeable row */}
      <GestureDetector gesture={pan}>
        <Animated.View style={animatedStyle}>
          <ListItem
            title={title}
            subtitle={subtitle}
            trailing={trailing}
            onPress={onPress}
            className="bg-card"
          />
        </Animated.View>
      </GestureDetector>
    </View>
  );
}
