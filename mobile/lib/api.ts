import { useAuth } from '@clerk/clerk-expo';
import { File, type Directory } from 'expo-file-system';
import { useRef } from 'react';

const BASE_URL = `${process.env.EXPO_PUBLIC_API_URL ?? 'http://localhost:8080'}/api/v1`;

export class AuthError extends Error {
  constructor(message = 'Session expired') {
    super(message);
    this.name = 'AuthError';
  }
}

// ApiError carries the HTTP status and parsed response body so callers and the
// global error handler can branch on them and show a useful message instead of
// a bare "GET /path failed: 404".
export class ApiError extends Error {
  status: number;
  body: unknown;
  /** The API's own message, when it sent one. Safe to show to the user for 4xx
   *  responses, where the message describes what they did rather than a fault. */
  detail: string | null;

  constructor(method: string, path: string, status: number, body: unknown) {
    const detail = extractMessage(body);
    super(
      detail
        ? `${method} ${path} failed (${status}): ${detail}`
        : `${method} ${path} failed: ${status}`,
    );
    this.name = 'ApiError';
    this.status = status;
    this.body = body;
    this.detail = detail;
  }
}

// extractMessage pulls a human-readable message out of an API error body. Echo's
// HTTPError serializes as { "message": "..." }, which is what the Go API returns.
function extractMessage(body: unknown): string | null {
  if (body && typeof body === 'object' && 'message' in body) {
    const m = (body as { message?: unknown }).message;
    if (typeof m === 'string' && m.length > 0) return m;
  }
  return null;
}

// buildApiError reads (and best-effort JSON-parses) a non-OK response body and
// wraps it in an ApiError. Body parsing never throws — it falls back to null.
async function buildApiError(method: string, path: string, res: Response): Promise<ApiError> {
  let body: unknown = null;
  try {
    const text = await res.text();
    body = text ? JSON.parse(text) : null;
  } catch {
    body = null;
  }
  return new ApiError(method, path, res.status, body);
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

function downloadErrorStatus(error: unknown): number | null {
  if (!(error instanceof Error)) return null;
  const match = error.message.match(/response has status:?\s*(\d{3})/i);
  return match ? Number(match[1]) : null;
}

// useApiClient returns a typed client bound to the current Clerk session.
// Use this inside TanStack Query queryFns and mutationFns.
export function useApiClient() {
  const { getToken, isSignedIn } = useAuth();
  const isSignedInRef = useRef(isSignedIn);
  isSignedInRef.current = isSignedIn;

  async function getAuthToken(options?: { skipCache: boolean }): Promise<string> {
    const token = await getToken(options);
    if (token) return token;
    if (!isSignedInRef.current) throw new AuthError();
    throw new Error('Could not obtain an auth token');
  }

  // A 401 usually means the token expired in transit: Clerk session JWTs live
  // 60s and the client-side cache serves tokens with as little as ~6s left, so
  // a slow request (e.g. a photo upload on a weak connection) can outlive its
  // token. The Clerk *session* is typically still valid, so force-mint a fresh
  // token and retry once. Only a second 401 — or a dead session (null token) —
  // is treated as an expired session, which signs the user out app-wide.
  // Retrying is side-effect-safe for all methods: the API's auth middleware
  // rejects before any handler runs.
  async function request(method: string, path: string, options: RequestInit = {}): Promise<Response> {
    let res = await apiFetch(path, await getAuthToken(), { ...options, method });
    if (res.status === 401) {
      res = await apiFetch(path, await getAuthToken({ skipCache: true }), { ...options, method });
      if (res.status === 401) throw new AuthError('Unauthorized');
    }
    if (!res.ok) throw await buildApiError(method, path, res);
    return res;
  }

  async function get<T>(path: string): Promise<T> {
    const res = await request('GET', path);
    return res.json() as Promise<T>;
  }

  async function post<T>(path: string, body: unknown): Promise<T> {
    const res = await request('POST', path, { body: JSON.stringify(body) });
    return res.json() as Promise<T>;
  }

  async function put<T>(path: string, body: unknown): Promise<T> {
    const res = await request('PUT', path, { body: JSON.stringify(body) });
    return res.json() as Promise<T>;
  }

  async function patch<T>(path: string, body: unknown): Promise<T> {
    const res = await request('PATCH', path, { body: JSON.stringify(body) });
    return res.json() as Promise<T>;
  }

  async function del(path: string): Promise<void> {
    await request('DELETE', path);
  }

  async function downloadFile(path: string, directory: Directory): Promise<File> {
    async function downloadWithToken(token: string): Promise<File> {
      const downloaded = await File.downloadFileAsync(`${BASE_URL}${path}`, directory, {
        headers: { Authorization: `Bearer ${token}` },
        idempotent: true,
      });
      return new File(downloaded.uri);
    }

    try {
      return await downloadWithToken(await getAuthToken());
    } catch (error) {
      const status = downloadErrorStatus(error);
      if (status !== 401) {
        if (status !== null) throw new ApiError('GET', path, status, null);
        throw error;
      }
    }

    try {
      return await downloadWithToken(await getAuthToken({ skipCache: true }));
    } catch (error) {
      const status = downloadErrorStatus(error);
      if (status === 401) throw new AuthError('Unauthorized');
      if (status !== null) throw new ApiError('GET', path, status, null);
      throw error;
    }
  }

  return { get, post, put, patch, del, downloadFile };
}
