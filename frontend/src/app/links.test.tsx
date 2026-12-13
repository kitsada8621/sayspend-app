import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { apiUrl, failure, loggedOut, success, shell } from '../test/api';
import { App } from './App';
import './i18n';
import { router } from './router';

const server = setupServer(...shell);
beforeAll(() => server.listen({ onUnhandledFrame: 'error' }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

// A token of its own keeps one test's cached answer away from the next.
let count = 0;
let TOKEN = '';
const info = (purpose: 'invitation' | 'passwordReset') =>
  success({ purpose, email: 'malee@example.com', expiresAt: '2026-01-08T00:00:00Z' });

const TEXT = {
  th: {
    subtitle: 'ผู้ช่วยการเงินส่วนตัว',
    account: 'บัญชี',
    invitation: 'ตั้งรหัสผ่านเพื่อเริ่มใช้งาน',
    reset: 'ตั้งรหัสผ่านใหม่',
    password: 'รหัสผ่านใหม่',
    confirm: 'ยืนยันรหัสผ่านใหม่',
    save: 'บันทึก',
    done: 'ตั้งรหัสผ่านแล้ว เข้าสู่ระบบได้เลย',
    login: 'ไปหน้าเข้าสู่ระบบ',
    tooShort: 'รหัสผ่านต้องมีอย่างน้อย 8 ตัวอักษร',
    mismatch: 'รหัสผ่านใหม่ไม่ตรงกัน',
    dead: 'ใช้ลิงก์นี้ไม่ได้',
    retry: 'ลองอีกครั้ง',
  },
  en: {
    subtitle: 'Personal finance assistant',
    account: 'Account',
    invitation: 'Set a password to get started',
    reset: 'Set a new password',
    password: 'New password',
    confirm: 'Confirm new password',
    save: 'Save',
    done: 'Your password is set. You can log in now.',
    login: 'Go to login',
    tooShort: 'The password must be at least 8 characters',
    mismatch: 'The new passwords do not match',
    dead: 'This link cannot be used',
    retry: 'Try again',
  },
};

describe.each(['th', 'en'] as const)('the set-password page in %s', (language) => {
  const text = TEXT[language];
  const field = (label: string) => screen.getByLabelText(label, { selector: 'input' });

  async function openLink() {
    const user = userEvent.setup();
    // The address is in place before the app starts, as when the link is opened.
    await router.navigate(`/set-password#${TOKEN}`);
    render(<App />);
    return user;
  }

  async function fill(user: ReturnType<typeof userEvent.setup>, password: string, confirm = password) {
    await user.type(field(text.password), password);
    await user.type(field(text.confirm), confirm);
    await user.click(screen.getByRole('button', { name: text.save }));
  }

  beforeEach(async () => {
    await i18n.changeLanguage(language);
    server.use(loggedOut);
    TOKEN = String(++count).padStart(52, 'T');
    await router.navigate('/');
  });

  it('lets an invited person set a password, without logging in', async () => {
    let sent: unknown;
    let asked: string | null = null;
    server.use(
      http.get(apiUrl(`/auth/links/${TOKEN}`), ({ request }) => {
        asked = request.headers.get('Accept-Language');
        return info('invitation');
      }),
      http.post(apiUrl(`/auth/links/${TOKEN}`), async ({ request }) => {
        sent = await request.json();
        return success();
      }),
    );
    const user = await openLink();

    expect(await screen.findByRole('heading', { level: 1, name: text.invitation })).toBeTruthy();
    expect(screen.getByText('malee@example.com', { exact: false })).toBeTruthy();
    await fill(user, 'chosen-password');

    expect(await screen.findByText(text.done)).toBeTruthy();
    expect(sent).toEqual({ password: 'chosen-password' });
    expect(asked).toBe(language);
    expect(screen.getByRole('link', { name: text.login }).getAttribute('href')).toBe('/login');
  });

  it('shows the brand, and the account as a label and value row', async () => {
    server.use(http.get(apiUrl(`/auth/links/${TOKEN}`), () => info('invitation')));
    await openLink();
    await screen.findByRole('heading', { level: 1, name: text.invitation });

    const main = within(screen.getByRole('main'));
    expect(main.getByText('SaySpend')).toBeTruthy();
    expect(main.getByText(text.subtitle)).toBeTruthy();
    expect(main.getByRole('term').textContent).toBe(text.account);
    expect(main.getByRole('definition').textContent).toBe('malee@example.com');
  });

  it('titles a Reset Link differently and checks the passwords before sending', async () => {
    server.use(http.get(apiUrl(`/auth/links/${TOKEN}`), () => info('passwordReset')));
    const user = await openLink();
    await screen.findByRole('heading', { level: 1, name: text.reset });

    await fill(user, 'short');
    expect(screen.getByText(text.tooShort)).toBeTruthy();
    await user.clear(field(text.password));
    await user.clear(field(text.confirm));
    await fill(user, 'chosen-password', 'chosen-passw0rd');
    expect(screen.getByText(text.mismatch)).toBeTruthy();
  });

  it.each([
    [422, 'BUSINESS_RULE_VIOLATION', 'server says expired'],
    [422, 'BUSINESS_RULE_VIOLATION', 'server says used'],
    [404, 'NOT_FOUND', 'server says unknown'],
  ])('shows a dead end for a %s %s link: %s', async (status, code, message) => {
    server.use(http.get(apiUrl(`/auth/links/${TOKEN}`), () => failure(status, code, message)));

    await openLink();

    expect(await screen.findByRole('heading', { level: 1, name: text.dead })).toBeTruthy();
    expect(screen.getByRole('alert').textContent).toContain(message);
    expect(screen.queryByLabelText(text.password, { selector: 'input' })).toBeNull();
  });

  it('shows the dead end when the link stops working before saving', async () => {
    server.use(
      http.get(apiUrl(`/auth/links/${TOKEN}`), () => info('invitation')),
      http.post(apiUrl(`/auth/links/${TOKEN}`), () => failure(422, 'BUSINESS_RULE_VIOLATION', 'server says used')),
    );
    const user = await openLink();
    await screen.findByRole('heading', { level: 1, name: text.invitation });

    await fill(user, 'chosen-password');

    expect(await screen.findByRole('heading', { level: 1, name: text.dead })).toBeTruthy();
    expect(screen.getByRole('alert').textContent).toContain('server says used');
  });

  it('offers to try again after a failure that may pass', async () => {
    server.use(
      http.get(apiUrl(`/auth/links/${TOKEN}`), () => failure(429, 'RATE_LIMITED', 'server says wait'), { once: true }),
    );
    const user = await openLink();
    expect((await screen.findByRole('alert')).textContent).toContain('server says wait');
    server.use(http.get(apiUrl(`/auth/links/${TOKEN}`), () => info('invitation')));

    await user.click(screen.getByRole('button', { name: text.retry }));

    expect(await screen.findByRole('heading', { level: 1, name: text.invitation })).toBeTruthy();
  });
});
