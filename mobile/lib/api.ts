import { useAuth } from '@clerk/clerk-expo';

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
  // FormData bodies must NOT get an explicit Content-Type — fetch sets
  // multipart/form-data with the correct boundary itself. The JSON default
  // only applies to non-FormData bodies.
  const isFormData = options.body instanceof FormData;
  const headers: HeadersInit = {
    ...(isFormData ? {} : { 'Content-Type': 'application/json' }),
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
    if (!res.ok) throw await buildApiError('GET', path, res);
    return res.json() as Promise<T>;
  }

  async function post<T>(path: string, body: unknown): Promise<T> {
    const token = await getAuthToken();
    const res = await apiFetch(path, token, {
      method: 'POST',
      body: JSON.stringify(body),
    });
    if (res.status === 401) throw new AuthError('Unauthorized');
    if (!res.ok) throw await buildApiError('POST', path, res);
    return res.json() as Promise<T>;
  }

  async function postForm<T>(path: string, form: FormData): Promise<T> {
    const token = await getAuthToken();
    const res = await apiFetch(path, token, {
      method: 'POST',
      body: form,
    });
    if (res.status === 401) throw new AuthError('Unauthorized');
    if (!res.ok) throw await buildApiError('POST', path, res);
    return res.json() as Promise<T>;
  }

  async function patch<T>(path: string, body: unknown): Promise<T> {
    const token = await getAuthToken();
    const res = await apiFetch(path, token, {
      method: 'PATCH',
      body: JSON.stringify(body),
    });
    if (res.status === 401) throw new AuthError('Unauthorized');
    if (!res.ok) throw await buildApiError('PATCH', path, res);
    return res.json() as Promise<T>;
  }

  async function del(path: string): Promise<void> {
    const token = await getAuthToken();
    const res = await apiFetch(path, token, { method: 'DELETE' });
    if (res.status === 401) throw new AuthError('Unauthorized');
    if (!res.ok) throw await buildApiError('DELETE', path, res);
  }

  return { get, post, postForm, patch, del };
}
