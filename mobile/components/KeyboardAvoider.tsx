import { PropsWithChildren, useEffect, useRef } from "react";
import { Animated, Keyboard, KeyboardEvent, Platform } from "react-native";

/**
 * Lifts its content when the keyboard opens and lowers it when the keyboard
 * closes, holding a steady offset the whole time the keyboard stays open.
 *
 * React Native's KeyboardAvoidingView tracks the live keyboard height, so it
 * moves on every keyboard-frame change. Moving between the email and secure
 * password fields keeps the keyboard open but makes iOS report several frame
 * changes in quick succession (its accessory bar reconfigures), and each one
 * re-centers the vertically centered sign-in form — the flash in REC-22. Keying
 * the offset on open-vs-closed rather than live height means a field switch
 * (open -> still open) never changes the offset, so the form stays put.
 */
export function KeyboardAvoider({ children }: PropsWithChildren) {
  const paddingBottom = useRef(new Animated.Value(0)).current;
  const keyboardOpen = useRef(false);

  useEffect(() => {
    const animateTo = (height: number, duration: number) =>
      Animated.timing(paddingBottom, {
        toValue: height,
        duration: duration > 0 ? duration : 250,
        useNativeDriver: false,
      }).start();

    const showEvent =
      Platform.OS === "ios" ? "keyboardWillShow" : "keyboardDidShow";
    const hideEvent =
      Platform.OS === "ios" ? "keyboardWillHide" : "keyboardDidHide";

    // subscription to the show/hide events
    const showSub = Keyboard.addListener(showEvent, (e: KeyboardEvent) => {
      if (keyboardOpen.current) return; // ignore frame changes while open
      keyboardOpen.current = true;
      animateTo(e.endCoordinates.height, e.duration);
    });
    const hideSub = Keyboard.addListener(hideEvent, (e: KeyboardEvent) => {
      keyboardOpen.current = false;
      animateTo(0, e.duration);
    });

    return () => {
      showSub.remove();
      hideSub.remove();
    };
  }, [paddingBottom]);

  return (
    <Animated.View style={{ flex: 1, paddingBottom }}>{children}</Animated.View>
  );
}
