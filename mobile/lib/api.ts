import { useAuth } from '@clerk/clerk-expo';

const BASE_URL = `${process.env.EXPO_PUBLIC_API_URL ?? 'http://localhost:8080'}/api/v1`;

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
