import i18n from 'i18next';
import type { ApiFieldError, ApiResponse } from '../types/api';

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

export async function request<T>(path: string, init: RequestInit = {}): Promise<ApiResponse<T>> {
  const headers = new Headers(init.headers);
  headers.set('Accept-Language', i18n.language);

  let response: Response;
  try {
    response = await fetch(new URL(BASE_PATH + path, window.location.origin), { ...init, headers });
  } catch (error) {
    // An aborted request is not a failure to report.
    if (init.signal?.aborted) throw error;
    throw unexpectedError(0);
  }

  const body = (await response.json().catch((error: unknown) => {
    if (init.signal?.aborted) throw error;
    return null;
  })) as ApiResponse<T> | null;
  if (!body?.code) throw unexpectedError(response.status);
  if (!response.ok) throw new ApiError(response.status, body.code, body.message, body.errors);
  return body;
}
