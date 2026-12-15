import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { apiUrl, failure, shell, success, USER } from '../test/api';
import { App } from './App';
import './i18n';
import { router } from './router';

const server = setupServer(...shell);
beforeAll(() => server.listen({ onUnhandledFrame: 'error' }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

const TEXT = {
  th: {
    profile: 'โปรไฟล์',
    displayName: 'ชื่อที่แสดง',
    save: 'บันทึก',
    saved: 'บันทึกโปรไฟล์แล้ว',
    blank: 'กรอกชื่อ หรือเว้นว่างเพื่อล้างชื่อ',
    tooLong: 'ข้อความยาวเกินไป',
  },
  en: {
    profile: 'Profile',
    displayName: 'Display name',
    save: 'Save',
    saved: 'Profile saved',
    blank: 'Enter a name, or leave it empty to remove it',
    tooLong: 'This value is too long',
  },
};

const withName = (displayName?: string) =>
  http.post(apiUrl('/auth/refresh'), () =>
    success({ accessToken: 'access-1', expiresIn: 900, user: { ...USER, ...(displayName && { displayName }) } }),
  );

describe.each(['th', 'en'] as const)('the display name in %s', (language) => {
  const text = TEXT[language];
  const field = () => screen.getByLabelText(text.displayName, { selector: 'input' });
  const save = () => screen.getByRole('button', { name: text.save });

  beforeEach(async () => {
    await i18n.changeLanguage(language);
    await router.navigate('/settings/profile');
  });

  async function openProfile() {
    const user = userEvent.setup();
    render(<App />);
    await screen.findByRole('region', { name: text.profile });
    return user;
  }

  it('shows only the email in the account row, with its letter, when there is no name', async () => {
    server.use(withName());
    await openProfile();

    expect(screen.getAllByText(USER.email).length).toBeGreaterThan(0);
    expect(screen.getByText('S')).toBeTruthy();
    expect(field()).toHaveProperty('value', '');
  });

  it('shows the name with the email under it, and the letter of the name', async () => {
    server.use(withName('Aof'));
    await openProfile();

    const name = screen.getAllByText('Aof').find((element) => element.tagName === 'P');
    expect(name?.nextElementSibling?.textContent).toBe(USER.email);
    expect(screen.getByText('A')).toBeTruthy();
    expect(field()).toHaveProperty('value', 'Aof');
  });

  it('saves a name, and the account row follows at once', async () => {
    server.use(withName());
    let body: unknown;
    server.use(
      http.put(apiUrl('/me'), async ({ request }) => {
        body = await request.json();
        return success({ ...USER, displayName: 'Aof' });
      }),
    );
    const user = await openProfile();

    await user.type(field(), '  Aof ');
    await user.click(save());

    expect(await screen.findByText(text.saved)).toBeTruthy();
    expect(body).toEqual({ displayName: 'Aof' });
    expect(screen.getByText('A')).toBeTruthy();
    expect(screen.queryByText('S')).toBeNull();
  });

  it('clears the name when the field is emptied', async () => {
    server.use(withName('Aof'));
    let body: unknown;
    server.use(
      http.put(apiUrl('/me'), async ({ request }) => {
        body = await request.json();
        return success(USER);
      }),
    );
    const user = await openProfile();

    await user.clear(field());
    await user.click(save());

    expect(await screen.findByText(text.saved)).toBeTruthy();
    expect(body).toEqual({ displayName: '' });
    expect(screen.getByText('S')).toBeTruthy();
    expect(screen.queryByText('Aof')).toBeNull();
  });

  it('refuses a name of only spaces or of more than 100 characters without calling the server', async () => {
    server.use(withName());
    const user = await openProfile();

    await user.type(field(), '   ');
    await user.click(save());
    expect(await screen.findByText(text.blank)).toBeTruthy();

    await user.clear(field());
    await user.click(screen.getByLabelText(text.displayName, { selector: 'input' }));
    await user.paste('ก'.repeat(101));
    await user.click(save());
    expect(await screen.findByText(text.tooLong)).toBeTruthy();
  });

  it("shows the server's validation message under the field", async () => {
    server.use(
      withName(),
      http.put(apiUrl('/me'), () => failure(400, 'VALIDATION_ERROR', 'The data is invalid', [{ field: 'displayName', message: 'From the server' }])),
    );
    const user = await openProfile();

    await user.type(field(), 'Aof');
    await user.click(save());

    expect(await screen.findByText('From the server')).toBeTruthy();
    expect(screen.queryByText(text.saved)).toBeNull();
  });
});
