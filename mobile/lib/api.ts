import { useAuth } from '@clerk/clerk-expo';

const BASE_URL = `${process.env.EXPO_PUBLIC_API_URL ?? 'http://localhost:8080'}/api/v1`;

export class AuthError extends Error {
  constructor(message = 'Session expired') {
    super(message);
    this.name = 'AuthError';
  }
}

async function apiFetch(
  path: string,
  token: string,
  options: RequestInit = {},
): Promise<Response> {
  const headers: HeadersInit = {
    'Content-Type': 'application/json',
    Authorization: `Bearer ${token}`,
    ...options.headers,
  };

  return fetch(`${BASE_URL}${path}`, { ...options, headers });
}

// useApiClient returns a typed client bound to the current Clerk session.
// Use this inside TanStack Query queryFns and mutationFns.
export function useApiClient() {
  const { getToken } = useAuth();

  async function getAuthToken(): Promise<string> {
    const token = await getToken();
    if (!token) throw new AuthError();
    return token;
  }

  async function get<T>(path: string): Promise<T> {
    const token = await getAuthToken();
    const res = await apiFetch(path, token);
    if (res.status === 401) throw new AuthError('Unauthorized');
    if (!res.ok) throw new Error(`GET ${path} failed: ${res.status}`);
    return res.json() as Promise<T>;
  }

  async function post<T>(path: string, body: unknown): Promise<T> {
    const token = await getAuthToken();
    const res = await apiFetch(path, token, {
      method: 'POST',
      body: JSON.stringify(body),
    });
    if (res.status === 401) throw new AuthError('Unauthorized');
    if (!res.ok) throw new Error(`POST ${path} failed: ${res.status}`);
    return res.json() as Promise<T>;
  }

  async function patch<T>(path: string, body: unknown): Promise<T> {
    const token = await getAuthToken();
    const res = await apiFetch(path, token, {
      method: 'PATCH',
      body: JSON.stringify(body),
    });
    if (res.status === 401) throw new AuthError('Unauthorized');
    if (!res.ok) throw new Error(`PATCH ${path} failed: ${res.status}`);
    return res.json() as Promise<T>;
  }

  async function del(path: string): Promise<void> {
    const token = await getAuthToken();
    const res = await apiFetch(path, token, { method: 'DELETE' });
    if (res.status === 401) throw new AuthError('Unauthorized');
    if (!res.ok) throw new Error(`DELETE ${path} failed: ${res.status}`);
  }

  return { get, post, patch, del };
}
