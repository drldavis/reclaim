# Plan: Task 10 — Mobile App Scaffolding

## Context
The Go API is operational (tasks 3–9). This task bootstraps the mobile client. The app lives in a `mobile/` subdirectory at the repo root to keep Go source and React Native source cleanly separated. The stack is Expo SDK 51+ with managed workflow, Expo Router v3 for file-based routing, Clerk for auth, TanStack Query for server state, Zustand for UI state, and React Hook Form for future form handling. No real API calls are wired beyond a health-check smoke test; placeholder screens stub every route. The goal is a runnable app where auth flow works end-to-end and all route files exist.

---

## Step 1 — Initialize the Expo Project

Run from the repo root:

```bash
npx create-expo-app@latest mobile --template blank-typescript
cd mobile
```

This produces a standard managed workflow project with TypeScript. Delete the default `App.tsx` — Expo Router replaces it with the `app/` directory convention.

Enable Expo Router by setting the entry point in `package.json`:

```json
{
  "main": "expo-router/entry"
}
```

And add the scheme and router plugin to `app.json`:

```json
{
  "expo": {
    "scheme": "reclaim",
    "web": { "bundler": "metro" },
    "plugins": ["expo-router"]
  }
}
```

---

## Step 2 — Install Dependencies

Use `npx expo install` for packages that must be version-matched to the Expo SDK (native modules and Expo-maintained packages). Use `npm install` for pure JS packages.

**Expo-managed installs (`npx expo install`):**

```bash
npx expo install expo-router expo-linking expo-constants expo-status-bar expo-secure-store react-native-screens react-native-safe-area-context @react-native-async-storage/async-storage
```

**Clerk:**

```bash
npx expo install @clerk/clerk-expo
```

**Pure JS installs (`npm install`):**

```bash
npm install @tanstack/react-query zustand react-hook-form
```

After installing, run `npx expo install --check` to confirm no SDK version mismatches.

---

## Step 3 — Environment Variables

Create `mobile/.env.local` (gitignored) from the example below. Expo exposes variables prefixed with `EXPO_PUBLIC_` to the JS bundle at build time via `process.env`.

### `mobile/.env.local.example`
```
EXPO_PUBLIC_CLERK_PUBLISHABLE_KEY=pk_test_...
EXPO_PUBLIC_API_URL=http://localhost:8080
```

Add `mobile/.env.local` to `.gitignore` (or the root `.gitignore` if it already covers the mobile directory).

---

## Step 4 — File Structure

All files to create, organized by purpose:

```
mobile/
├── .env.local.example
├── app.json                         # Expo config (scheme, router plugin)
├── app/
│   ├── _layout.tsx                  # Root layout: ClerkProvider + QueryClientProvider
│   ├── (auth)/
│   │   └── sign-in.tsx              # Clerk sign-in screen
│   └── (app)/
│       ├── _layout.tsx              # Auth guard + redirect to sign-in
│       ├── index.tsx                # Jobs list (home) — placeholder
│       ├── jobs/
│       │   ├── new.tsx              # Create job form — placeholder
│       │   └── [id]/
│       │       ├── index.tsx        # Job detail — placeholder
│       │       ├── edit.tsx         # Edit job — placeholder
│       │       ├── tasks/
│       │       │   ├── new.tsx      # Add task — placeholder
│       │       │   └── [taskId].tsx # Task detail — placeholder
│       │       └── documents/
│       │           ├── new.tsx      # Document type picker — placeholder
│       │           └── [docId].tsx  # Document form — placeholder
│       └── packets/
│           └── [id].tsx             # Packet status — placeholder
└── lib/
    ├── api.ts                       # Typed fetch wrapper with Clerk JWT
    └── store.ts                     # Zustand UI state store
```

---

## Step 5 — Root Layout (`app/_layout.tsx`)

Wraps the entire app in `ClerkProvider` and `QueryClientProvider`. This is the single place both providers are mounted.

```tsx
import { ClerkProvider } from '@clerk/clerk-expo';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Slot } from 'expo-router';
import * as SecureStore from 'expo-secure-store';

const queryClient = new QueryClient();

// Clerk requires a token cache backed by SecureStore on native.
const tokenCache = {
  async getToken(key: string) {
    return SecureStore.getItemAsync(key);
  },
  async saveToken(key: string, value: string) {
    return SecureStore.setItemAsync(key, value);
  },
};

export default function RootLayout() {
  return (
    <ClerkProvider
      publishableKey={process.env.EXPO_PUBLIC_CLERK_PUBLISHABLE_KEY!}
      tokenCache={tokenCache}
    >
      <QueryClientProvider client={queryClient}>
        <Slot />
      </QueryClientProvider>
    </ClerkProvider>
  );
}
```

Notes:
- `queryClient` is created outside the component so it is not recreated on re-render.
- `SecureStore` is the Clerk-recommended token cache for Expo — it encrypts the session token at rest on device.
- `Slot` renders whichever child segment Expo Router resolves.

---

## Step 6 — Auth Guard (`app/(app)/_layout.tsx`)

Redirects unauthenticated users to the sign-in screen. Authenticated users pass through to the `(app)` route group.

```tsx
import { useAuth } from '@clerk/clerk-expo';
import { Redirect, Stack } from 'expo-router';

export default function AppLayout() {
  const { isSignedIn, isLoaded } = useAuth();

  // Wait for Clerk to restore the session before making a routing decision.
  if (!isLoaded) {
    return null;
  }

  if (!isSignedIn) {
    return <Redirect href="/(auth)/sign-in" />;
  }

  return <Stack />;
}
```

Notes:
- Returning `null` while `!isLoaded` prevents a flash of the sign-in screen for users who are already authenticated.
- `<Stack />` renders the child routes as a stack navigator; swap for `<Tabs />` if a tab bar is added later.

---

## Step 7 — Sign-In Screen (`app/(auth)/sign-in.tsx`)

Uses Clerk's `useSignIn` hook. Email + password for now; OAuth providers can be added later without changing the screen structure.

```tsx
import { useSignIn } from '@clerk/clerk-expo';
import { useRouter } from 'expo-router';
import { useState } from 'react';
import { Button, Text, TextInput, View, StyleSheet, Alert } from 'react-native';

export default function SignInScreen() {
  const { signIn, setActive, isLoaded } = useSignIn();
  const router = useRouter();

  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [loading, setLoading] = useState(false);

  async function handleSignIn() {
    if (!isLoaded) return;

    setLoading(true);
    try {
      const result = await signIn.create({
        identifier: email,
        password,
      });

      if (result.status === 'complete') {
        await setActive({ session: result.createdSessionId });
        router.replace('/(app)');
      }
    } catch (err: any) {
      Alert.alert('Sign-in failed', err.errors?.[0]?.message ?? 'Unknown error');
    } finally {
      setLoading(false);
    }
  }

  return (
    <View style={styles.container}>
      <Text style={styles.title}>Reclaim</Text>
      <TextInput
        style={styles.input}
        placeholder="Email"
        autoCapitalize="none"
        keyboardType="email-address"
        value={email}
        onChangeText={setEmail}
      />
      <TextInput
        style={styles.input}
        placeholder="Password"
        secureTextEntry
        value={password}
        onChangeText={setPassword}
      />
      <Button title={loading ? 'Signing in…' : 'Sign In'} onPress={handleSignIn} disabled={loading} />
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, justifyContent: 'center', padding: 24 },
  title: { fontSize: 28, fontWeight: 'bold', marginBottom: 32, textAlign: 'center' },
  input: {
    borderWidth: 1, borderColor: '#ccc', borderRadius: 8,
    padding: 12, marginBottom: 16, fontSize: 16,
  },
});
```

---

## Step 8 — API Client (`lib/api.ts`)

A thin `fetch` wrapper that attaches the Clerk JWT to every request. All TanStack Query hooks import from this module.

```ts
import { useAuth } from '@clerk/clerk-expo';

const BASE_URL = process.env.EXPO_PUBLIC_API_URL ?? 'http://localhost:8080';

// apiFetch is the raw fetch wrapper. Prefer the hook-based helpers below for
// use inside React components and query functions.
async function apiFetch(
  path: string,
  token: string | null,
  options: RequestInit = {},
): Promise<Response> {
  const headers: HeadersInit = {
    'Content-Type': 'application/json',
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
    ...options.headers,
  };

  return fetch(`${BASE_URL}${path}`, { ...options, headers });
}

// useApiClient returns a typed client bound to the current Clerk session.
// Use this inside TanStack Query queryFns and mutationFns.
export function useApiClient() {
  const { getToken } = useAuth();

  async function get<T>(path: string): Promise<T> {
    const token = await getToken();
    const res = await apiFetch(path, token);
    if (!res.ok) throw new Error(`GET ${path} failed: ${res.status}`);
    return res.json() as Promise<T>;
  }

  async function post<T>(path: string, body: unknown): Promise<T> {
    const token = await getToken();
    const res = await apiFetch(path, token, {
      method: 'POST',
      body: JSON.stringify(body),
    });
    if (!res.ok) throw new Error(`POST ${path} failed: ${res.status}`);
    return res.json() as Promise<T>;
  }

  async function patch<T>(path: string, body: unknown): Promise<T> {
    const token = await getToken();
    const res = await apiFetch(path, token, {
      method: 'PATCH',
      body: JSON.stringify(body),
    });
    if (!res.ok) throw new Error(`PATCH ${path} failed: ${res.status}`);
    return res.json() as Promise<T>;
  }

  async function del(path: string): Promise<void> {
    const token = await getToken();
    const res = await apiFetch(path, token, { method: 'DELETE' });
    if (!res.ok) throw new Error(`DELETE ${path} failed: ${res.status}`);
  }

  return { get, post, patch, del };
}
```

Notes:
- `useApiClient` is a hook because it calls `useAuth`, so it follows the rules of hooks (must be called at the top level of a component or another hook).
- Pass the result of `useApiClient()` into your `queryFn` closures — do not call `useApiClient` inside the `queryFn` directly (it won't be a valid hook call context at that point).
- The health-check usage pattern (see Verification) demonstrates the correct pattern.

---

## Step 9 — Zustand Store (`lib/store.ts`)

Initial UI state store. Populated with camera flow and modal state as scaffolding; expanded in later tasks.

```ts
import { create } from 'zustand';

interface UIState {
  cameraFlowActive: boolean;
  activeModal: string | null;
  setCameraFlowActive: (active: boolean) => void;
  setActiveModal: (modal: string | null) => void;
}

export const useUIStore = create<UIState>((set) => ({
  cameraFlowActive: false,
  activeModal: null,
  setCameraFlowActive: (active) => set({ cameraFlowActive: active }),
  setActiveModal: (modal) => set({ activeModal: modal }),
}));
```

---

## Step 10 — Placeholder Screens

Every route file not covered above renders only its route name as text. This confirms routing is wired correctly without requiring real UI. Pattern:

```tsx
// app/(app)/index.tsx
import { Text, View } from 'react-native';

export default function JobsListScreen() {
  return (
    <View style={{ flex: 1, alignItems: 'center', justifyContent: 'center' }}>
      <Text>Screen: (app)/index — Jobs List</Text>
    </View>
  );
}
```

Apply the same pattern to all remaining routes:

| File | Screen label |
|---|---|
| `app/(app)/index.tsx` | `(app)/index — Jobs List` |
| `app/(app)/jobs/new.tsx` | `(app)/jobs/new — Create Job` |
| `app/(app)/jobs/[id]/index.tsx` | `(app)/jobs/[id] — Job Detail` |
| `app/(app)/jobs/[id]/edit.tsx` | `(app)/jobs/[id]/edit — Edit Job` |
| `app/(app)/jobs/[id]/tasks/new.tsx` | `(app)/jobs/[id]/tasks/new — Add Task` |
| `app/(app)/jobs/[id]/tasks/[taskId].tsx` | `(app)/jobs/[id]/tasks/[taskId] — Task Detail` |
| `app/(app)/jobs/[id]/documents/new.tsx` | `(app)/jobs/[id]/documents/new — Document Picker` |
| `app/(app)/jobs/[id]/documents/[docId].tsx` | `(app)/jobs/[id]/documents/[docId] — Document Form` |
| `app/(app)/packets/[id].tsx` | `(app)/packets/[id] — Packet Status` |

---

## Step 11 — Health-Check Query (Smoke Test)

Add a TanStack Query call to `app/(app)/index.tsx` (the jobs list placeholder) to confirm the JWT is attached and reaches the API. Remove or replace this once real data is wired.

```tsx
import { useQuery } from '@tanstack/react-query';
import { useApiClient } from '../../lib/api';
import { Text, View } from 'react-native';

export default function JobsListScreen() {
  const api = useApiClient();

  const { data, isLoading, error } = useQuery({
    queryKey: ['health'],
    queryFn: () => api.get<{ status: string }>('/health'),
  });

  return (
    <View style={{ flex: 1, alignItems: 'center', justifyContent: 'center' }}>
      <Text>Screen: (app)/index — Jobs List</Text>
      {isLoading && <Text>Checking API…</Text>}
      {error && <Text>API error: {String(error)}</Text>}
      {data && <Text>API status: {data.status}</Text>}
    </View>
  );
}
```

---

## Verification

- [ ] `cd mobile && npx expo start` launches without TypeScript or Metro errors
- [ ] On a simulator/device with no stored session: app loads the sign-in screen at `/(auth)/sign-in`
- [ ] Signing in with a valid Clerk account transitions to `/(app)/index` (jobs list placeholder)
- [ ] Signing out (manually clear session or add a temporary sign-out button calling `signOut()` from `useAuth`) redirects back to sign-in
- [ ] Navigating to every route in the table above renders its placeholder text without crashing
- [ ] The health-check query on the jobs list screen shows `API status: ok` (requires the Go API to be running locally on `EXPO_PUBLIC_API_URL`)
- [ ] Network inspector (Expo Dev Tools or Charles) confirms the `Authorization: Bearer <token>` header is present on the `/health` request
- [ ] `npx expo install --check` reports no SDK version mismatches
- [ ] `lib/store.ts` Zustand store is importable; `useUIStore.getState()` returns `{ cameraFlowActive: false, activeModal: null }` in a dev console test
