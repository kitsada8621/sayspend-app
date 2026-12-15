import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { apiUrl, loggedIn, success, shell, USER } from '../test/api';
import { setViewport } from '../test/viewport';
import { App } from './App';
import './i18n';
import { router } from './router';

const server = setupServer(...shell);
beforeAll(() => server.listen({ onUnhandledFrame: 'error' }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

const TEXT = {
  th: {
    menu: 'เมนูตั้งค่า',
    back: 'กลับไปตั้งค่า',
    pages: ['โปรไฟล์', 'รหัสผ่าน', 'ผู้ช่วย AI', 'การแสดงผล'],
    email: 'อีเมล',
    accountMenu: 'เมนูบัญชี',
    changePassword: 'เปลี่ยนรหัสผ่าน',
    current: 'รหัสผ่านปัจจุบัน',
    consent: 'ความยินยอม (PDPA)',
    language: 'ภาษา',
    theme: 'ธีม',
  },
  en: {
    menu: 'Settings menu',
    back: 'Back to Settings',
    pages: ['Profile', 'Password', 'AI assistant', 'Display'],
    email: 'Email',
    accountMenu: 'Account menu',
    changePassword: 'Change password',
    current: 'Current password',
    consent: 'Consent (PDPA)',
    language: 'Language',
    theme: 'Theme',
  },
};
const PATHS = ['/settings/profile', '/settings/password', '/settings/assistant', '/settings/display'];

describe.each(['th', 'en'] as const)('Settings sub-pages in %s', (language) => {
  const text = TEXT[language];

  beforeEach(async () => {
    await i18n.changeLanguage(language);
    server.use(
      loggedIn,
      http.get(apiUrl('/consent'), () => success({ currentVersion: '1', accepted: true, acceptedAt: '2026-12-01T00:00:00Z' })),
      http.get(apiUrl('/llm-settings'), () => success()),
    );
    await router.navigate('/');
  });

  const menu = () => within(screen.getByRole('navigation', { name: text.menu }));
  const path = () => router.state.location.pathname;

  describe('on a desktop', () => {
    it('opens โปรไฟล์ first, with the menu on the left and the current sub-page highlighted', async () => {
      await router.navigate('/settings');
      render(<App />);

      await screen.findByRole('region', { name: text.pages[0] });
      expect(path()).toBe('/settings/profile');
      expect(menu().getAllByRole('link').map((link) => link.textContent)).toEqual(text.pages);
      expect(menu().getAllByRole('link').map((link) => link.getAttribute('aria-current'))).toEqual(['page', null, null, null]);
      expect(screen.queryByRole('link', { name: text.back })).toBeNull();
    });

    it('shows the email, read-only, on โปรไฟล์', async () => {
      await router.navigate('/settings/profile');
      render(<App />);

      const profile = within(await screen.findByRole('region', { name: text.pages[0] }));
      expect(profile.getByText(text.email).nextElementSibling?.textContent).toBe(USER.email);
      expect(profile.getAllByRole('textbox')).toHaveLength(1);
      expect(profile.queryByDisplayValue(USER.email)).toBeNull();
    });

    it.each(PATHS.map((to, i) => [to, i] as const))('lands on the same sub-page for a link or refresh to %s', async (to, i) => {
      await router.navigate(to);
      render(<App />);

      await screen.findByRole('region', { name: text.pages[i] === text.pages[2] ? text.consent : text.pages[i] });
      expect(path()).toBe(to);
      expect(menu().getByRole('link', { name: text.pages[i] }).getAttribute('aria-current')).toBe('page');
    });

    it('moves between sub-pages from the menu', async () => {
      const user = userEvent.setup();
      await router.navigate('/settings/profile');
      render(<App />);
      await screen.findByRole('region', { name: text.pages[0] });

      await user.click(menu().getByRole('link', { name: text.pages[3] }));

      expect(await screen.findByRole('group', { name: text.theme })).toBeTruthy();
      expect(path()).toBe('/settings/display');
      expect(screen.getByRole('group', { name: text.language })).toBeTruthy();
    });

    it('shows รหัสผ่าน with only the password form', async () => {
      await router.navigate('/settings/password');
      render(<App />);

      await screen.findByLabelText(text.current, { selector: 'input' });
      expect(screen.queryByRole('region', { name: 'LLM' })).toBeNull();
      expect(screen.queryByRole('group', { name: text.theme })).toBeNull();
    });

    it('shows the Consent before the LLM on ผู้ช่วย AI', async () => {
      await router.navigate('/settings/assistant');
      render(<App />);

      const consent = await screen.findByRole('region', { name: text.consent });
      const llm = await screen.findByRole('region', { name: 'LLM' });
      expect(consent.compareDocumentPosition(llm) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    });

    it('offers โปรไฟล์ and เปลี่ยนรหัสผ่าน in the account menu, each opening its own sub-page', async () => {
      const user = userEvent.setup();
      render(<App />);

      await user.click(await screen.findByRole('button', { name: text.accountMenu }));
      expect(screen.getAllByRole('menuitem').map((item) => item.textContent)).toEqual([
        text.pages[0],
        text.changePassword,
        expect.any(String),
      ]);
      await user.click(screen.getByRole('menuitem', { name: text.changePassword }));
      await screen.findByLabelText(text.current, { selector: 'input' });
      expect(path()).toBe('/settings/password');

      await user.click(screen.getByRole('button', { name: text.accountMenu }));
      await user.click(screen.getByRole('menuitem', { name: text.pages[0] }));
      await screen.findByRole('region', { name: text.pages[0] });
      expect(path()).toBe('/settings/profile');
    });
  });

  describe('on a phone', () => {
    beforeEach(() => setViewport({ width: 390, dark: false }));

    it('shows /settings as a list of the sub-pages', async () => {
      await router.navigate('/settings');
      render(<App />);

      await screen.findByRole('navigation', { name: text.menu });
      expect(menu().getAllByRole('link').map((link) => link.textContent)).toEqual(text.pages);
      expect(path()).toBe('/settings');
      expect(screen.queryByRole('region')).toBeNull();
    });

    it('opens a sub-page full screen with a way back to the list', async () => {
      const user = userEvent.setup();
      await router.navigate('/settings');
      render(<App />);

      await screen.findByRole('navigation', { name: text.menu });
      await user.click(menu().getByRole('link', { name: text.pages[0] }));
      await screen.findByRole('region', { name: text.pages[0] });
      expect(path()).toBe('/settings/profile');
      expect(screen.queryByRole('navigation', { name: text.menu })).toBeNull();

      await user.click(screen.getByRole('link', { name: text.back }));
      await screen.findByRole('navigation', { name: text.menu });
      expect(path()).toBe('/settings');
    });

    it('lands on the same sub-page for a link or refresh', async () => {
      await router.navigate('/settings/display');
      render(<App />);

      expect(await screen.findByRole('group', { name: text.theme })).toBeTruthy();
      expect(screen.getByRole('link', { name: text.back })).toBeTruthy();
    });
  });

  it('is usable in dark mode', async () => {
    setViewport({ width: 1280, dark: true });
    await router.navigate('/settings/display');
    render(<App />);

    expect(await screen.findByRole('group', { name: text.theme })).toBeTruthy();
    expect(document.documentElement.classList.contains('dark')).toBe(true);
  });
});
