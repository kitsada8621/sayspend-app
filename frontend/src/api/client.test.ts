import i18n from 'i18next';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import '../app/i18n';
import { apiUrl, failure, session, success } from '../test/api';
import { ApiError, onSessionExpired, request, setAccessToken } from './client';

const server = setupServer();
beforeAll(() => server.listen({ onUnhandledFrame: 'error' }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

const url = `${window.location.origin}/api/v1/things`;

describe.each(['th', 'en'])('api client in %s', (language) => {
  it('sends Accept-Language and unwraps the data', async () => {
    await i18n.changeLanguage(language);
    server.use(
      http.get(url, ({ request }) =>
        HttpResponse.json({ status: 200, code: 'SUCCESS', message: 'OK', data: request.headers.get('Accept-Language'), traceId: 't' }),
      ),
    );

    await expect(request('/things')).resolves.toMatchObject({ data: language });
  });
});

describe('api client errors', () => {
  it('converts an error envelope to ApiError', async () => {
    const errors = [{ field: 'amount', message: 'กรุณากรอกข้อมูลช่องนี้' }];
    server.use(
      http.get(url, () =>
        HttpResponse.json({ status: 400, code: 'VALIDATION_ERROR', message: 'ข้อมูลไม่ถูกต้อง', errors, traceId: 't' }, { status: 400 }),
      ),
    );

    const failure = await request('/things').catch((error: unknown) => error);

    expect(failure).toBeInstanceOf(ApiError);
    expect(failure).toMatchObject({ status: 400, code: 'VALIDATION_ERROR', message: 'ข้อมูลไม่ถูกต้อง', errors });
  });

  it.each([
    ['a proxy error page', () => new HttpResponse('<html>Bad Gateway</html>', { status: 502 }), 502],
    ['a network failure', () => HttpResponse.error(), 0],
  ])('converts %s to a localized ApiError', async (_name, respond, status) => {
    await i18n.changeLanguage('en');
    server.use(http.get(url, respond));

    await expect(request('/things')).rejects.toMatchObject({
      name: 'ApiError',
      status,
      code: 'INTERNAL_ERROR',
      message: 'Something went wrong',
      errors: [],
    });
  });

  // Stubs fetch because MSW cannot abort between the headers and the body.
  it('passes an abort through, even while the body is being read', async () => {
    const controller = new AbortController();
    const response = new Response('{}');
    vi.spyOn(response, 'json').mockImplementation(() => {
      controller.abort();
      return Promise.reject(controller.signal.reason);
    });
    vi.spyOn(window, 'fetch').mockResolvedValueOnce(response);

    await expect(request('/things', { signal: controller.signal })).rejects.toMatchObject({ name: 'AbortError' });
  });
});

describe('api client with an expired access token', () => {
  const expired = () => failure(401, 'TOKEN_EXPIRED', 'expired');
  // Answers only the access token the refresh hands out.
  const things = http.get(url, ({ request }) =>
    request.headers.get('Authorization') === 'Bearer access-2' ? success('ok') : expired(),
  );
  let refreshes = 0;
  let ended = 0;

  beforeEach(() => {
    refreshes = 0;
    ended = 0;
    setAccessToken('access-1');
    onSessionExpired(() => (ended += 1));
    server.use(
      http.post(apiUrl('/auth/refresh'), () => {
        refreshes += 1;
        return session('access-2');
      }),
    );
  });

  it('refreshes once for requests that fail together, then repeats them', async () => {
    server.use(things);

    const results = await Promise.all([request('/things'), request('/things')]);

    expect(results.map((result) => result.data)).toEqual(['ok', 'ok']);
    expect(refreshes).toBe(1);
    expect(ended).toBe(0);
  });

  it('ends the session when the repeated request is still refused', async () => {
    server.use(http.get(url, expired));

    await expect(request('/things')).rejects.toMatchObject({ code: 'TOKEN_EXPIRED' });
    expect(refreshes).toBe(1);
    expect(ended).toBe(1);
  });

  it.each([
    ['cannot be reached', () => HttpResponse.error(), 0],
    ['is broken', () => failure(500, 'INTERNAL_ERROR', 'broken'), 500],
  ])('ends the session when the refresh %s', async (_name, respond, status) => {
    server.use(things, http.post(apiUrl('/auth/refresh'), respond));

    await expect(request('/things')).rejects.toMatchObject({ status });
    expect(ended).toBe(1);
  });

  it('ends the session when the refresh is refused', async () => {
    server.use(things, http.post(apiUrl('/auth/refresh'), () => failure(401, 'UNAUTHORIZED', 'Please log in')));

    await expect(request('/things')).rejects.toMatchObject({ code: 'UNAUTHORIZED' });
    expect(ended).toBe(1);
  });
});
