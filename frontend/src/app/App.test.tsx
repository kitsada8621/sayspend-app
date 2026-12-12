import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { setupServer } from 'msw/node';
import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { loggedIn, shell } from '../test/api';
import { setViewport } from '../test/viewport';
import { detectLanguage, LANGUAGE_STORAGE_KEY } from '../utils/language';
import { App } from './App';
import './i18n';

const server = setupServer(loggedIn, ...shell);
beforeAll(() => server.listen({ onUnhandledFrame: 'error' }));
afterAll(() => server.close());

const TEXT = {
  th: {
    menu: ['แชต', 'รายรับรายจ่าย', 'แดชบอร์ด', 'จัดการ', 'ตั้งค่า'],
    navigation: 'เมนูหลัก',
    openMenu: 'เปิดเมนู',
    language: 'ภาษา',
    theme: 'ธีม',
    dark: 'มืด',
  },
  en: {
    menu: ['Chat', 'Expenses', 'Dashboard', 'Manage', 'Settings'],
    navigation: 'Main menu',
    openMenu: 'Open menu',
    language: 'Language',
    theme: 'Theme',
    dark: 'Dark',
  },
};

describe.each(['th', 'en'] as const)('app shell in %s', (language) => {
  const text = TEXT[language];

  beforeEach(async () => {
    window.history.pushState(null, '', '/');
    await i18n.changeLanguage(language);
  });

  it('shows the five menu entries in the sidebar on desktop', async () => {
    render(<App />);

    const nav = await screen.findByRole('navigation', { name: text.navigation });
    expect(within(nav).getAllByRole('link').map((link) => link.textContent)).toEqual(text.menu);
    expect(screen.queryByRole('button', { name: text.openMenu })).toBeNull();
  });

  it('opens each page from the menu', async () => {
    const user = userEvent.setup();
    render(<App />);

    for (const entry of text.menu.toReversed()) {
      await user.click(await screen.findByRole('link', { name: entry }));
      expect(await screen.findByRole('heading', { level: 1, name: entry })).toBeTruthy();
    }
  });

  it('keeps the menu in a drawer on mobile', async () => {
    setViewport({ width: 390, dark: false });
    const user = userEvent.setup();
    render(<App />);

    await screen.findByRole('heading', { level: 1 });
    expect(screen.queryByRole('link', { name: text.menu[1] })).toBeNull();

    await user.click(screen.getByRole('button', { name: text.openMenu }));
    await user.click(await screen.findByRole('link', { name: text.menu[1] }));

    expect(await screen.findByRole('heading', { level: 1, name: text.menu[1] })).toBeTruthy();
    await expect.poll(() => screen.queryByRole('link', { name: text.menu[1] })).toBeNull();
  });

  it('lets the User override the theme and remembers it', async () => {
    const user = userEvent.setup();
    render(<App />);

    await user.click(await screen.findByRole('button', { name: text.theme }));
    await user.click(screen.getByRole('menuitem', { name: text.dark }));

    expect(document.documentElement.classList.contains('dark')).toBe(true);
    expect(localStorage.getItem('mui-mode')).toBe('dark');
  });
});

describe('language', () => {
  it('can be switched by the User and is remembered', async () => {
    window.history.pushState(null, '', '/');
    await i18n.changeLanguage('th');
    const user = userEvent.setup();
    render(<App />);

    await user.click(await screen.findByRole('button', { name: 'ภาษา' }));
    await user.click(screen.getByRole('menuitem', { name: 'English' }));

    expect(await screen.findByRole('navigation', { name: 'Main menu' })).toBeTruthy();
    expect(document.documentElement.lang).toBe('en');
    expect(detectLanguage(localStorage.getItem(LANGUAGE_STORAGE_KEY), ['th-TH'])).toBe('en');
  });

  it.each([
    [['th-TH', 'en'], 'th'],
    [['th'], 'th'],
    [['en-US'], 'en'],
    [['fr-FR', 'th'], 'en'],
    [[], 'en'],
  ])('defaults to the browser language %j as %s', (browserLanguages, expected) => {
    expect(detectLanguage(null, browserLanguages)).toBe(expected);
  });
});

describe('theme', () => {
  it('follows the OS until the User overrides it', async () => {
    setViewport({ width: 1280, dark: true });
    window.history.pushState(null, '', '/');
    render(<App />);

    await screen.findByRole('heading', { level: 1 });
    expect(document.documentElement.classList.contains('dark')).toBe(true);
  });
});
