import { useSignIn } from "@clerk/clerk-expo";
import { useLocalSearchParams, useRouter } from "expo-router";
import { useState } from "react";
import {
  View,
  KeyboardAvoidingView,
  Keyboard,
  Platform,
  Pressable,
} from "react-native";
import { Button, Input, Text } from "../../components/ui";
import { useFieldFocus } from "../../lib/useFieldFocus";

export default function SignInScreen() {
  const { signIn, setActive, isLoaded } = useSignIn();
  const router = useRouter();
  const params = useLocalSearchParams<{ error?: string }>();

  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(params.error ?? null);

  const { registerRef, focusField } = useFieldFocus<"email" | "password">();

  async function handleSignIn() {
    if (!isLoaded) return;

    setError(null);
    setLoading(true);
    try {
      const result = await signIn.create({
        identifier: email,
        password,
      });

      if (result.status === "complete") {
        await setActive({ session: result.createdSessionId });
        router.replace("/(app)");
      } else {
        setError(`Sign-in incomplete (${result.status})`);
      }
    } catch (err: any) {
      setError(
        err.errors?.[0]?.message ?? "Something went wrong. Please try again.",
      );
    } finally {
      setLoading(false);
    }
  }

  return (
    <KeyboardAvoidingView
      className="flex-1 bg-background"
      behavior={Platform.OS === "ios" ? "padding" : undefined}
    >
      <Pressable
        className="flex-1 px-6 justify-center"
        onPress={Keyboard.dismiss}
        accessible={false}
      >
        {/* Form content */}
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
    </KeyboardAvoidingView>
  );
}
