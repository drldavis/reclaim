import '../global.css';
import { ClerkProvider, useAuth } from '@clerk/clerk-expo';
import { tokenCache } from '@clerk/clerk-expo/token-cache';
import { BottomSheetModalProvider } from '@gorhom/bottom-sheet';
import { DarkTheme, ThemeProvider, type Theme } from '@react-navigation/native';
import { MutationCache, QueryCache, QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { router, Slot } from 'expo-router';
import { useRef, useState } from 'react';
import { ActivityIndicator, Alert, View } from 'react-native';
import { GestureHandlerRootView } from 'react-native-gesture-handler';
import { ApiError, AuthError } from '../lib/api';
import { dark } from '../lib/colors';
import { logger } from '../lib/logger';
import { consumeSignInNotice, setSignInNotice } from '../lib/signInNotice';

const AppTheme: Theme = {
  ...DarkTheme,
  colors: {
    ...DarkTheme.colors,
    background: dark.background,
    card: dark.background,
    text: dark.foreground,
    border: dark.border,
  },
};

// Prevents duplicate signOut calls when multiple concurrent queries fail with AuthError.
let isHandlingAuthError = false;

function AuthedProviders({ children }: { children: React.ReactNode }) {
  const { signOut, isSignedIn } = useAuth();
  const signOutRef = useRef(signOut);
  signOutRef.current = signOut;
  const isSignedInRef = useRef(isSignedIn);
  isSignedInRef.current = isSignedIn;

  const handleAuthError = async () => {
    if (isHandlingAuthError) return;
    if (!isSignedInRef.current) return;

    isHandlingAuthError = true;
    setSignInNotice('Session expired. Please sign in again.');

    try {
      await Promise.race([
        signOutRef.current().catch(() => {}),
        new Promise<void>((_, reject) =>
          setTimeout(() => reject(new Error('Sign-out timed out')), 10_000),
        ),
      ]);
      router.replace('/(auth)/sign-in');
      queryClient.clear();
    } catch (error) {
      consumeSignInNotice();
      logger.error('Auth error sign-out failed', error);
      Alert.alert("Couldn't sign out", 'Check your connection and try again.');
    } finally {
      isHandlingAuthError = false;
    }
  };

  // Single source of truth for the app-wide error policy, shared by both caches:
  //   - AuthError (missing token / 401)      -> sign out
  //   - any other error                       -> log it
  //   - mutations only                        -> also surface an Alert
  // Queries deliberately don't Alert: a failed read belongs inline on the screen
  // that owns it (which can show a retry and survive background refetches), so
  // every query-driven screen renders its own error state. Mutations are
  // one-shot user actions with no such surface, so the Alert is their fallback.
  const handleError = (
    error: unknown,
    kind: 'query' | 'mutation',
    handlesErrorLocally = false,
  ) => {
    if (error instanceof AuthError) {
      handleAuthError();
      return;
    }
    logger.error(`${kind} error`, error);
    if (kind !== 'mutation' || handlesErrorLocally) return;

    // A 409 means the server rejected what was asked for, not that it broke —
    // its message names the cause (e.g. an item already on the job), so show
    // that instead of the "POST /path failed (409)" form built for logs.
    if (error instanceof ApiError && error.status === 409 && error.detail) {
      Alert.alert('Already added', error.detail);
      return;
    }
    Alert.alert(
      'Something went wrong',
      error instanceof Error ? error.message : 'Please try again.',
    );
  };

  const [queryClient] = useState(
    () =>
      new QueryClient({
        queryCache: new QueryCache({
          onError: (error) => handleError(error, 'query'),
        }),
        mutationCache: new MutationCache({
          onError: (error, _variables, _context, mutation) =>
            handleError(
              error,
              'mutation',
              mutation.meta?.handlesErrorLocally === true,
            ),
        }),
        defaultOptions: {
          queries: {
            retry: (failureCount, error) => !(error instanceof AuthError) && failureCount < 2,
            // Treat data as fresh for 5 minutes so navigating back to a screen
            // renders cached data without firing a redundant background refetch
            // on every mount. The user's own edits already invalidate the
            // specific keys they touch, so this only suppresses wasteful
            // re-fetches, not updates the user just made.
            staleTime: 5 * 60 * 1000,
            // Keep unused query data around past staleTime so revisiting a
            // screen after a short detour is an instant cache hit rather than a
            // cold load.
            gcTime: 10 * 60 * 1000,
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
    <GestureHandlerRootView style={{ flex: 1, backgroundColor: dark.background }}>
      <BottomSheetModalProvider>
        <ClerkProvider
          publishableKey={process.env.EXPO_PUBLIC_CLERK_PUBLISHABLE_KEY!}
          tokenCache={tokenCache}
          experimental={{ rethrowOfflineNetworkErrors: true }}
        >
          <ThemeProvider value={AppTheme}>
            <AuthedProviders>
              <LoadingGuard />
            </AuthedProviders>
          </ThemeProvider>
        </ClerkProvider>
      </BottomSheetModalProvider>
    </GestureHandlerRootView>
  );
}
