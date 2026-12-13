import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { apiUrl, failure, loggedIn, success, shell } from '../test/api';
import { App } from './App';
import './i18n';
import { router } from './router';

const server = setupServer(...shell);
beforeAll(() => server.listen({ onUnhandledFrame: 'error' }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

const TEXT = {
  th: {
    menu: 'เมนูบัญชี',
    menuItem: 'เปลี่ยนรหัสผ่าน',
    account: 'บัญชี',
    current: 'รหัสผ่านปัจจุบัน',
    next: 'รหัสผ่านใหม่',
    confirm: 'ยืนยันรหัสผ่านใหม่',
    save: 'บันทึก',
    required: 'กรุณากรอกข้อมูลช่องนี้',
    tooShort: 'รหัสผ่านต้องมีอย่างน้อย 8 ตัวอักษร',
    tooLong: 'ข้อความยาวเกินไป',
    mismatch: 'รหัสผ่านใหม่ไม่ตรงกัน',
    changed: 'เปลี่ยนรหัสผ่านแล้ว',
  },
  en: {
    menu: 'Account menu',
    menuItem: 'Change password',
    account: 'Account',
    current: 'Current password',
    next: 'New password',
    confirm: 'Confirm new password',
    save: 'Save',
    required: 'This field is required',
    tooShort: 'The password must be at least 8 characters',
    tooLong: 'This value is too long',
    mismatch: 'The new passwords do not match',
    changed: 'Password changed',
  },
};

describe.each(['th', 'en'] as const)('changing the password in %s', (language) => {
  const text = TEXT[language];
  const field = (name: string) => screen.getByLabelText(name, { selector: 'input' });
  const account = () => screen.getByRole('region', { name: text.account });
  const save = () => within(account()).getByRole('button', { name: text.save });

  async function chooseInMenu(user: ReturnType<typeof userEvent.setup>) {
    await user.click(await screen.findByRole('button', { name: text.menu }));
    await user.click(screen.getByRole('menuitem', { name: text.menuItem }));
  }

  async function openPage() {
    const user = userEvent.setup();
    render(<App />);
    await chooseInMenu(user);
    await screen.findByRole('region', { name: text.account });
    return user;
  }

  async function fill(user: ReturnType<typeof userEvent.setup>, current: string, next: string, confirm = next) {
    for (const [name, value] of [[text.current, current], [text.next, next], [text.confirm, confirm]] as const) {
      await user.clear(field(name));
      if (value) await user.type(field(name), value);
    }
    await user.click(save());
  }

  beforeEach(async () => {
    await i18n.changeLanguage(language);
    server.use(loggedIn);
    await router.navigate('/');
  });

  it('opens the Account section of Settings from the account menu, not a dialog', async () => {
    const user = await openPage();

    expect(router.state.location.pathname).toBe('/settings');
    expect(screen.queryByRole('dialog')).toBeNull();
    await waitFor(() => expect(document.activeElement).toBe(account()));

    // Choosing it again on that page brings the section back into view.
    (document.activeElement as HTMLElement).blur();
    await chooseInMenu(user);
    await waitFor(() => expect(document.activeElement).toBe(account()));
  });

  it('sends the current and new password, then says it worked', async () => {
    let sent: unknown;
    server.use(
      http.put(apiUrl('/me/password'), async ({ request }) => {
        sent = await request.json();
        return success();
      }),
    );
    const user = await openPage();

    await fill(user, 'old-password', 'new-password');

    expect(await screen.findByText(text.changed)).toBeTruthy();
    expect(sent).toEqual({ currentPassword: 'old-password', newPassword: 'new-password' });
    await waitFor(() => expect((field(text.current) as HTMLInputElement).value).toBe(''));
  });

  it('checks the fields before asking the server', async () => {
    const user = await openPage();

    await user.click(save());
    expect(screen.getAllByText(text.required)).toHaveLength(3);

    await fill(user, 'old-password', '1234567');
    expect(screen.getByText(text.tooShort)).toBeTruthy();

    await fill(user, 'old-password', 'a'.repeat(129));
    expect(screen.getByText(text.tooLong)).toBeTruthy();

    await fill(user, 'old-password', 'new-password', 'new-passwore');
    expect(screen.getByText(text.mismatch)).toBeTruthy();
    // Typing a password over the limit takes seconds when the other test files run too.
  }, 15_000);

  it('shows the server validation errors under their fields', async () => {
    server.use(
      http.put(apiUrl('/me/password'), () =>
        failure(400, 'VALIDATION_ERROR', 'invalid', [
          { field: 'currentPassword', message: 'server says wrong password' },
          { field: 'newPassword', message: 'server says weak password' },
        ]),
      ),
    );
    const user = await openPage();

    await fill(user, 'old-password', 'new-password');

    expect(await screen.findByText('server says wrong password')).toBeTruthy();
    expect(field(text.current).getAttribute('aria-invalid')).toBe('true');
    expect(field(text.next).getAttribute('aria-invalid')).toBe('true');
    expect(screen.getByText('server says weak password')).toBeTruthy();
    // The field messages say it all, so there is no banner.
    expect(within(account()).queryByRole('alert')).toBeNull();
  });

  it('shows other server errors as they are', async () => {
    server.use(http.put(apiUrl('/me/password'), () => failure(429, 'RATE_LIMITED', 'server says slow down')));
    const user = await openPage();

    await fill(user, 'old-password', 'new-password');

    expect((await within(account()).findByRole('alert')).textContent).toContain('server says slow down');
  });

  it('forgets what was typed when the User leaves the page', async () => {
    const user = await openPage();
    await user.type(field(text.current), 'old-password');

    await router.navigate('/');
    await chooseInMenu(user);
    await screen.findByRole('region', { name: text.account });

    expect((field(text.current) as HTMLInputElement).value).toBe('');
  });
});
