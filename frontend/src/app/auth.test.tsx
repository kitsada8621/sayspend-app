import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { apiUrl, failure, loggedIn, loggedOut, session, success, USER, shell } from '../test/api';
import { App } from './App';
import './i18n';
import { router } from './router';

const server = setupServer(...shell);
beforeAll(() => server.listen({ onUnhandledFrame: 'error' }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

const TEXT = {
  th: {
    subtitle: 'ผู้ช่วยการเงินส่วนตัว',
    email: 'อีเมล',
    password: 'รหัสผ่าน',
    submit: 'เข้าสู่ระบบ',
    required: 'กรุณากรอกข้อมูลช่องนี้',
    invalidEmail: 'กรุณากรอกอีเมลให้ถูกต้อง',
    logout: 'ออกจากระบบ',
    cancel: 'ยกเลิก',
    menu: 'เมนูบัญชี',
    expenses: 'รายรับรายจ่าย',
  },
  en: {
    subtitle: 'Personal finance assistant',
    email: 'Email',
    password: 'Password',
    submit: 'Log in',
    required: 'This field is required',
    invalidEmail: 'Enter a valid email address',
    logout: 'Log out',
    cancel: 'Cancel',
    menu: 'Account menu',
    expenses: 'Expenses',
  },
};

describe.each(['th', 'en'] as const)('authentication in %s', (language) => {
  const text = TEXT[language];
  const email = () => screen.findByRole('textbox', { name: text.email });
  const password = () => screen.getByLabelText(text.password, { selector: 'input' });
  const submit = () => screen.getByRole('button', { name: text.submit });

  // The account menu asks before logging out.
  async function logOut(user: ReturnType<typeof userEvent.setup>) {
    await user.click(screen.getByRole('menuitem', { name: text.logout }));
    await user.click(within(await screen.findByRole('dialog')).getByRole('button', { name: text.logout }));
  }

  async function logIn(user: ReturnType<typeof userEvent.setup>) {
    await user.type(await email(), USER.email);
    await user.type(password(), 'correct horse');
    await user.click(submit());
  }

  beforeEach(async () => {
    await i18n.changeLanguage(language);
    server.use(loggedOut);
    await router.navigate('/');
  });

  it('sends a visitor to the login page, which offers no sign-up', async () => {
    await router.navigate('/expenses');
    render(<App />);

    expect(await email()).toBeTruthy();
    expect(window.location.pathname).toBe('/login');
    expect(screen.queryByRole('link')).toBeNull();
    expect(screen.queryByRole('navigation')).toBeNull();
  });

  it('tops the login card with the brand of the app', async () => {
    render(<App />);
    await email();

    const main = within(screen.getByRole('main'));
    expect(main.getByRole('heading', { level: 1, name: 'SaySpend' })).toBeTruthy();
    expect(main.getByText(text.subtitle)).toBeTruthy();
  });

  it('logs in and opens the page the User asked for', async () => {
    let sent: unknown;
    server.use(
      http.post(apiUrl('/auth/login'), async ({ request }) => {
        sent = await request.json();
        return session();
      }),
    );
    await router.navigate('/expenses');
    const user = userEvent.setup();
    render(<App />);

    await logIn(user);

    expect(await screen.findByRole('heading', { level: 1, name: text.expenses })).toBeTruthy();
    expect(sent).toEqual({ email: USER.email, password: 'correct horse' });
    expect(JSON.stringify({ ...localStorage, ...sessionStorage })).not.toContain('access-1');
  });

  it('checks the fields before asking the server', async () => {
    const user = userEvent.setup();
    render(<App />);

    await email();
    await user.click(submit());
    expect(screen.getAllByText(text.required)).toHaveLength(2);

    await user.type(await email(), 'somchai');
    await user.click(submit());
    expect(screen.getByText(text.invalidEmail)).toBeTruthy();
  });

  it('shows the messages of the server as they are', async () => {
    server.use(
      http.post(apiUrl('/auth/login'), () => failure(401, 'UNAUTHORIZED', 'server says no')),
    );
    const user = userEvent.setup();
    render(<App />);

    await logIn(user);
    expect((await screen.findByRole('alert')).textContent).toContain('server says no');

    server.use(
      http.post(apiUrl('/auth/login'), () =>
        failure(400, 'VALIDATION_ERROR', 'invalid', [{ field: 'email', message: 'server says bad email' }]),
      ),
    );
    await user.click(submit());
    expect(await screen.findByText('server says bad email')).toBeTruthy();
  });

  it('stays logged in after a reload', async () => {
    server.use(loggedIn);
    await router.navigate('/expenses');
    render(<App />);

    expect(await screen.findByRole('heading', { level: 1, name: text.expenses })).toBeTruthy();
    expect(screen.getByText(USER.email)).toBeTruthy();
  });

  it('logs out from the account menu', async () => {
    let authorization: string | null = null;
    server.use(
      loggedIn,
      http.post(apiUrl('/auth/logout'), ({ request }) => {
        authorization = request.headers.get('Authorization');
        return success();
      }),
    );
    const user = userEvent.setup();
    render(<App />);

    await user.click(await screen.findByRole('button', { name: text.menu }));
    await logOut(user);

    expect(await email()).toBeTruthy();
    expect(authorization).toBe('Bearer access-1');
  });

  it('stays logged in when logging out is cancelled', async () => {
    let called = false;
    server.use(
      loggedIn,
      http.post(apiUrl('/auth/logout'), () => {
        called = true;
        return success();
      }),
    );
    const user = userEvent.setup();
    render(<App />);

    await user.click(await screen.findByRole('button', { name: text.menu }));
    await user.click(screen.getByRole('menuitem', { name: text.logout }));
    await user.click(within(await screen.findByRole('dialog')).getByRole('button', { name: text.cancel }));

    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(called).toBe(false);
    expect(screen.getByRole('button', { name: text.menu })).toBeTruthy();
  });

  it('stays logged in and says why when logging out fails', async () => {
    server.use(loggedIn, http.post(apiUrl('/auth/logout'), () => failure(500, 'INTERNAL_ERROR', 'server is broken')));
    const user = userEvent.setup();
    render(<App />);

    await user.click(await screen.findByRole('button', { name: text.menu }));
    await logOut(user);

    expect((await screen.findByRole('alert')).textContent).toContain('server is broken');
    expect(screen.getByRole('button', { name: text.menu, hidden: true })).toBeTruthy();
  });

  it('stays logged in when logging out needs a refresh that breaks', async () => {
    server.use(
      http.post(apiUrl('/auth/refresh'), () => session(), { once: true }),
      http.post(apiUrl('/auth/logout'), () => failure(401, 'TOKEN_EXPIRED', 'expired')),
    );
    const user = userEvent.setup();
    render(<App />);
    await user.click(await screen.findByRole('button', { name: text.menu }));
    server.use(http.post(apiUrl('/auth/refresh'), () => failure(500, 'INTERNAL_ERROR', 'server is broken')));

    await logOut(user);

    expect((await screen.findByRole('alert')).textContent).toContain('server is broken');
  });

  it('gets a new access token to log out when the old one is refused', async () => {
    const used: (string | null)[] = [];
    server.use(
      http.post(apiUrl('/auth/refresh'), () => session(), { once: true }),
      http.post(apiUrl('/auth/refresh'), () => session('access-2')),
      http.post(apiUrl('/auth/logout'), ({ request }) => {
        used.push(request.headers.get('Authorization'));
        return used.length === 1 ? failure(401, 'UNAUTHORIZED', 'Please log in') : success();
      }),
    );
    const user = userEvent.setup();
    render(<App />);

    await user.click(await screen.findByRole('button', { name: text.menu }));
    await logOut(user);

    expect(await email()).toBeTruthy();
    expect(used).toEqual(['Bearer access-1', 'Bearer access-2']);
  });

  it('logs out when the session cannot be refreshed', async () => {
    server.use(
      http.post(apiUrl('/auth/refresh'), () => session(), { once: true }),
      http.post(apiUrl('/auth/logout'), () => failure(401, 'TOKEN_EXPIRED', 'expired')),
    );
    const user = userEvent.setup();
    render(<App />);

    // The refresh cookie is refused from here on: the default handler answers 401.
    await user.click(await screen.findByRole('button', { name: text.menu }));
    await logOut(user);

    expect(await email()).toBeTruthy();
  });

  it('shows the login page when the server cannot be reached', async () => {
    server.use(http.post(apiUrl('/auth/refresh'), () => HttpResponse.error()));
    render(<App />);

    expect(await email()).toBeTruthy();
  });
});
