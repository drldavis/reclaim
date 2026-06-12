import { useSignIn } from '@clerk/clerk-expo';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { useState } from 'react';
import { View } from 'react-native';
import { Button, Input, Text } from '../../components/ui';

export default function SignInScreen() {
  const { signIn, setActive, isLoaded } = useSignIn();
  const router = useRouter();
  const params = useLocalSearchParams<{ error?: string }>();

  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(params.error ?? null);

  async function handleSignIn() {
    if (!isLoaded) return;

    setError(null);
    setLoading(true);
    try {
      const result = await signIn.create({
        identifier: email,
        password,
      });

      if (result.status === 'complete') {
        await setActive({ session: result.createdSessionId });
        router.replace('/(app)');
      } else {
        setError(`Sign-in incomplete (${result.status})`);
      }
    } catch (err: any) {
      setError(err.errors?.[0]?.message ?? 'Something went wrong. Please try again.');
    } finally {
      setLoading(false);
    }
  }

  return (
    <View className="flex-1 bg-background px-6">
      {/* Top spacer — pushes content into the lower portion of the screen */}
      <View style={{ flex: 0.55 }} />

      {/* Form content */}
      <View>
        <Text className="text-4xl font-bold text-primary">reclaim</Text>
        <Text className="text-sm text-muted-foreground mt-1 mb-6">Water damage documentation</Text>

        <View className="gap-3">
          <Input
            placeholder="jtech@company.com"
            autoCapitalize="none"
            keyboardType="email-address"
            value={email}
            onChangeText={setEmail}
          />
          <Input
            placeholder="Password"
            secureTextEntry
            value={password}
            onChangeText={setPassword}
          />
        </View>

        <Button loading={loading} onPress={handleSignIn} className="mt-3">
          Sign In
        </Button>

        {error ? (
          <Text className="text-destructive text-sm text-center mt-3">{error}</Text>
        ) : null}

        <Text className="text-center text-muted-foreground text-xs mt-4">
          Secured by Clerk · Your company account
        </Text>
      </View>

      <View style={{ flex: 0.45 }} />
    </View>
  );
}
