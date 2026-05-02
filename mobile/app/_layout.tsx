import '../global.css';
import { ClerkProvider, useAuth } from '@clerk/clerk-expo';
import { BottomSheetModalProvider } from '@gorhom/bottom-sheet';
import { MutationCache, QueryCache, QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { router, Slot } from 'expo-router';
import { useRef, useState } from 'react';
import { ActivityIndicator, View } from 'react-native';
import { GestureHandlerRootView } from 'react-native-gesture-handler';
import * as SecureStore from 'expo-secure-store';
import { AuthError } from '../lib/api';

const tokenCache = {
  async getToken(key: string) {
    return SecureStore.getItemAsync(key);
  },
  async saveToken(key: string, value: string) {
    return SecureStore.setItemAsync(key, value);
  },
};

// Prevents duplicate signOut calls when multiple concurrent queries fail with AuthError.
let isHandlingAuthError = false;

function AuthedProviders({ children }: { children: React.ReactNode }) {
  const { signOut } = useAuth();
  const signOutRef = useRef(signOut);
  signOutRef.current = signOut;

  const [queryClient] = useState(
    () =>
      new QueryClient({
        queryCache: new QueryCache({
          onError: (error) => {
            if (error instanceof AuthError && !isHandlingAuthError) {
              isHandlingAuthError = true;
              void signOutRef.current().finally(() => {
                isHandlingAuthError = false;
              });
              router.replace('/(auth)/sign-in');
            }
          },
        }),
        mutationCache: new MutationCache({
          onError: (error) => {
            if (error instanceof AuthError && !isHandlingAuthError) {
              isHandlingAuthError = true;
              void signOutRef.current().finally(() => {
                isHandlingAuthError = false;
              });
              router.replace('/(auth)/sign-in');
            }
          },
        }),
        defaultOptions: {
          queries: {
            retry: (_, error) => !(error instanceof AuthError),
          },
        },
      }),
  );

  return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;
}

function LoadingGuard() {
  const { isLoaded } = useAuth();

  if (!isLoaded) {
    return (
      <View style={{ flex: 1, alignItems: 'center', justifyContent: 'center' }}>
        <ActivityIndicator size="large" />
      </View>
    );
  }

  return <Slot />;
}

export default function RootLayout() {
  return (
    <GestureHandlerRootView style={{ flex: 1, backgroundColor: '#0F172A' }}>
      <BottomSheetModalProvider>
        <ClerkProvider
          publishableKey={process.env.EXPO_PUBLIC_CLERK_PUBLISHABLE_KEY!}
          tokenCache={tokenCache}
        >
          <AuthedProviders>
            <LoadingGuard />
          </AuthedProviders>
        </ClerkProvider>
      </BottomSheetModalProvider>
    </GestureHandlerRootView>
  );
}
