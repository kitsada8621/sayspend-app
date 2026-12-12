import i18n from 'i18next';
import type { ApiFieldError, ApiResponse } from '../types/api';
import type { AuthToken } from '../types/auth';

const BASE_PATH = '/api/v1';

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
    readonly errors: ApiFieldError[] = [],
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

// For failures that carry no envelope: the network is down or a proxy answered.
function unexpectedError(status: number) {
  return new ApiError(status, 'INTERNAL_ERROR', i18n.t('common:error.unexpected'));
}

// The access token lives in memory only. The refresh token is a cookie that scripts cannot read.
let accessToken: string | null = null;
let notifySessionExpired = () => {};
let refreshing: Promise<AuthToken> | null = null;

export function setAccessToken(token: string | null) {
  accessToken = token;
}

/** Registers what happens when the session cannot be continued. */
export function onSessionExpired(listener: () => void) {
  notifySessionExpired = listener;
}

/** Trades the refresh cookie for a new access token. Callers at the same time share one request. */
export function refreshSession(): Promise<AuthToken> {
  refreshing ??= withRefreshLock(async () => {
    const { data } = await send<AuthToken>('/auth/refresh', { method: 'POST' });
    if (!data) throw unexpectedError(200);
    accessToken = data.accessToken;
    return data;
  }).finally(() => (refreshing = null));
  return refreshing;
}

// Tabs share the cookie, and a refresh token works once: two tabs refreshing with the same
// one would look like theft and end the session. So they take turns.
function withRefreshLock<T>(run: () => Promise<T>): Promise<T> {
  return 'locks' in navigator ? navigator.locks.request('sayspend-refresh', run) : run();
}

/** The options of a request that sends JSON. */
export function jsonBody(method: string, body: unknown): RequestInit {
  return { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) };
}

interface RequestOptions {
  // For logging out: after an outage the server still holds the session, so the User must
  // not be told it is gone. A refused refresh ends the session either way.
  keepSessionOnOutage?: boolean;
}

/** Calls the API. An expired access token is refreshed once and the request repeated. */
export function request<T>(path: string, init: RequestInit = {}, options: RequestOptions = {}) {
  return withFreshToken(() => send<T>(path, init), options);
}

/** Calls an endpoint that answers with a stream. Refusals are thrown like those of request. */
export function requestStream(path: string, init: RequestInit) {
  return withFreshToken(async () => {
    const response = await call(path, init);
    if (response.ok && response.body) return response.body;
    await envelopeOf(response, init);
    throw unexpectedError(response.status);
  });
}

async function withFreshToken<T>(
  attempt: () => Promise<T>,
  { keepSessionOnOutage = false }: RequestOptions = {},
): Promise<T> {
  const sentToken = accessToken;
  try {
    return await attempt();
  } catch (error) {
    if (!isExpired(error)) throw error;
  }

  // Another request may have refreshed while this one was on its way.
  if (accessToken === sentToken) {
    try {
      await refreshSession();
    } catch (error) {
      const refused = error instanceof ApiError && error.status === 401;
      if (refused || !keepSessionOnOutage) endSession();
      throw error;
    }
  }

  try {
    return await attempt();
  } catch (error) {
    if (isExpired(error)) endSession();
    throw error;
  }
}

function isExpired(error: unknown) {
  return error instanceof ApiError && error.code === 'TOKEN_EXPIRED';
}

function endSession() {
  accessToken = null;
  notifySessionExpired();
}

async function call(path: string, init: RequestInit) {
  const headers = new Headers(init.headers);
  headers.set('Accept-Language', i18n.language);
  if (accessToken) headers.set('Authorization', `Bearer ${accessToken}`);

  try {
    return await fetch(new URL(BASE_PATH + path, window.location.origin), { ...init, headers });
  } catch (error) {
    // An aborted request is not a failure to report.
    if (init.signal?.aborted) throw error;
    throw unexpectedError(0);
  }
}

// The envelope of a response, thrown as an ApiError when it reports a failure.
async function envelopeOf<T>(response: Response, init: RequestInit): Promise<ApiResponse<T>> {
  const body = (await response.json().catch((error: unknown) => {
    if (init.signal?.aborted) throw error;
    return null;
  })) as ApiResponse<T> | null;
  if (!body?.code) throw unexpectedError(response.status);
  if (!response.ok) throw new ApiError(response.status, body.code, body.message, body.errors);
  return body;
}

async function send<T>(path: string, init: RequestInit) {
  return envelopeOf<T>(await call(path, init), init);
}
