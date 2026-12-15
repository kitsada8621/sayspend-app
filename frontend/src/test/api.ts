import { http, HttpResponse } from 'msw';

export const USER = {
  id: 'u1',
  email: 'somchai@example.com',
  role: 'user',
  status: 'active',
  createdAt: '2026-01-01T00:00:00Z',
};

export const apiUrl = (path: string) => `${window.location.origin}/api/v1${path}`;

export function success(data?: unknown) {
  return HttpResponse.json({ status: 200, code: 'SUCCESS', message: 'OK', data, traceId: 't' });
}

export function failure(status: number, code: string, message: string, errors?: { field: string; message: string }[]) {
  return HttpResponse.json({ status, code, message, errors, traceId: 't' }, { status });
}

export const session = (accessToken = 'access-1') => success({ accessToken, expiresIn: 900, user: USER });

// The browser has a valid refresh cookie, so a reload stays logged in.
export const loggedIn = http.post(apiUrl('/auth/refresh'), () => session());
export const loggedOut = http.post(apiUrl('/auth/refresh'), () => failure(401, 'UNAUTHORIZED', 'Please log in'));

// What the sidebar and the chat page ask for on every visit: no Conversations, nothing set up.
export const shell = [
  http.get(apiUrl('/conversations'), () =>
    HttpResponse.json({
      status: 200,
      code: 'SUCCESS',
      message: 'OK',
      data: [],
      meta: { page: 1, pageSize: 20, totalItems: 0, totalPages: 0 },
      traceId: 't',
    }),
  ),
  http.get(apiUrl('/consent'), () => success({ currentVersion: '1', accepted: false })),
  http.get(apiUrl('/llm-settings'), () => success()),
];
