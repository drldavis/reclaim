import { useClerk, useSignIn } from "@clerk/clerk-expo";
import { useRouter } from "expo-router";
import { useEffect, useRef, useState } from "react";
import { View, Keyboard, Pressable } from "react-native";
import { KeyboardAvoider } from "../../components/KeyboardAvoider";
import { Button, Input, Text } from "../../components/ui";
import { consumeSignInNotice } from "../../lib/signInNotice";
import { describeSignInStatus } from "../../lib/signInStatus";
import { logger } from "../../lib/logger";
import { useFieldFocus } from "../../lib/useFieldFocus";

export default function SignInScreen() {
  const { signIn, setActive, isLoaded } = useSignIn();
  const { signOut } = useClerk();
  const router = useRouter();

  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Guards the session_exists retry so it can fire at most once per attempt.
  const hasRetriedRef = useRef(false);

  useEffect(() => {
    const notice = consumeSignInNotice();
    if (notice) setError(notice);
  }, []);

  const { registerRef, focusField } = useFieldFocus<"email" | "password">();

  async function handleSignIn() {
    if (!isLoaded) return;

    setError(null);
    setLoading(true);
    hasRetriedRef.current = false;

    try {
      const result = await signIn.create({
        identifier: email,
        password,
      });

      if (result.status === "complete") {
        await setActive({ session: result.createdSessionId });
        router.replace("/(app)");
      } else {
        logger.error("Sign-in incomplete", { status: result.status });
        setError(describeSignInStatus(result.status ?? ""));
      }
    } catch (err: any) {
      const clerkError = err.errors?.[0];
      if (clerkError?.code === "session_exists" && !hasRetriedRef.current) {
        hasRetriedRef.current = true;
        try {
          await signOut();
        } catch {
          // If sign-out also fails, fall through to normal error display.
        }
        return handleSignIn();
      }

      logger.error("Sign-in failed", { code: clerkError?.code, message: clerkError?.message });
      setError(
        clerkError?.message ?? "Something went wrong. Please try again.",
      );
    } finally {
      setLoading(false);
    }
  }

  // KeyboardAvoider (not RN's KeyboardAvoidingView): holds a steady offset
  // while the keyboard stays open, so switching between the email and secure
  // password fields doesn't re-center this form on every keyboard-frame change
  // — the flash in REC-22. See components/KeyboardAvoider.tsx.
  return (
    <KeyboardAvoider>
      <Pressable
        className="flex-1 bg-background px-6 justify-center"
        onPress={Keyboard.dismiss}
        accessible={false}
      >
        <View className="mb-8">
          <Text className="text-4xl font-bold text-primary">reclaim</Text>
          <Text className="text-footnote text-muted-foreground mt-1 mb-6">
            Water damage documentation
          </Text>

          <View className="gap-3">
            <Input
              ref={registerRef("email")}
              placeholder="jtech@company.com"
              accessibilityLabel="Email"
              autoCapitalize="none"
              autoCorrect={false}
              spellCheck={false}
              keyboardType="email-address"
              value={email}
              onChangeText={setEmail}
              returnKeyType="next"
              onSubmitEditing={() => focusField("password")}
            />
            <Input
              ref={registerRef("password")}
              placeholder="Password"
              accessibilityLabel="Password"
              secureTextEntry
              value={password}
              onChangeText={setPassword}
              returnKeyType="done"
              onSubmitEditing={handleSignIn}
            />
          </View>

          <Button loading={loading} onPress={handleSignIn} className="mt-3">
            Sign In
          </Button>

          {error ? (
            <Text className="text-destructive text-footnote text-center mt-3">
              {error}
            </Text>
          ) : null}

          <Text className="text-center text-muted-foreground text-micro mt-4">
            Secured by Clerk · Your company account
          </Text>
        </View>
      </Pressable>
    </KeyboardAvoider>
  );
}
