import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { apiUrl, failure, loggedIn, shell, success, USER } from '../test/api';
import { setViewport } from '../test/viewport';
import type { Conversation } from '../types/chat';
import { App } from './App';
import './i18n';
import { router } from './router';

const server = setupServer(loggedIn, ...shell);
beforeAll(() => server.listen({ onUnhandledFrame: 'error' }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

const TEXT = {
  th: {
    subtitle: 'ผู้ช่วยการเงินส่วนตัว',
    start: 'เริ่มบทสนทนาใหม่',
    navigation: 'เมนูหลัก',
    accountMenu: 'เมนูบัญชี',
    accountItems: ['โปรไฟล์', 'เปลี่ยนรหัสผ่าน', 'ออกจากระบบ'],
    history: 'ประวัติการสนทนา',
    appearance: 'Appearance',
    language: 'ภาษา',
    newChat: 'แชตใหม่',
    chat: 'แชต',
    expenses: 'รายรับรายจ่าย',
    groups: ['วันนี้', 'เมื่อวาน', '7 วันที่ผ่านมา', 'เก่ากว่านั้น'],
  },
  en: {
    subtitle: 'Personal finance assistant',
    start: 'Start a new conversation',
    navigation: 'Main menu',
    accountMenu: 'Account menu',
    accountItems: ['Profile', 'Change password', 'Log out'],
    history: 'Conversation history',
    appearance: 'Appearance',
    language: 'Language',
    newChat: 'New chat',
    chat: 'Chat',
    expenses: 'Expenses',
    groups: ['Today', 'Yesterday', 'Previous 7 days', 'Older'],
  },
};

/** An instant at a time of day of the User's own calendar, some days ago. */
function daysAgo(days: number, hours = 12, minutes = 0) {
  const at = new Date();
  at.setDate(at.getDate() - days);
  at.setHours(hours, minutes, 0, 0);
  return at.toISOString();
}

const conversation = (title: string, updatedAt: string): Conversation => ({
  id: crypto.randomUUID(),
  title,
  createdAt: updatedAt,
  updatedAt,
});

function paged(data: unknown[], page = 1, totalPages = 1) {
  return HttpResponse.json({
    status: 200,
    code: 'SUCCESS',
    message: 'OK',
    data,
    meta: { page, pageSize: 20, totalItems: data.length, totalPages },
    traceId: 't',
  });
}

const withConversations = (conversations: Conversation[]) =>
  http.get(apiUrl('/conversations'), () => paged(conversations));

describe.each(['th', 'en'] as const)('app shell per mockup in %s', (language) => {
  const text = TEXT[language];
  // The app keeps its cache between renders, so wait for a title of this test.
  async function history(title: string) {
    const link = await screen.findByRole('link', { name: title });
    const nav = screen.getByRole('navigation', { name: text.history });
    expect(nav.contains(link)).toBe(true);
    return nav;
  }

  beforeEach(async () => {
    await i18n.changeLanguage(language);
    await router.navigate('/');
  });

  const titlesIn = (nav: HTMLElement, group: string) =>
    within(within(nav).getByRole('list', { name: group }))
      .getAllByRole('link')
      .map((link) => link.textContent);

  it('lays out the sidebar: brand, new Conversation, history, menu, then account', async () => {
    server.use(withConversations([conversation('a talk', daysAgo(0))]));
    render(<App />);

    const inOrder = [
      screen.getByText.bind(screen, text.subtitle),
      () => screen.getByRole('link', { name: text.start }),
      () => screen.getByRole('navigation', { name: text.history }),
      () => screen.getByRole('navigation', { name: text.navigation }),
      () => screen.getByText(USER.email),
    ];
    await history('a talk');
    const elements = inOrder.map((find) => find());
    for (const [i, element] of elements.slice(1).entries()) {
      expect(elements[i].compareDocumentPosition(element) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    }
    // The avatar is the first letter of the email.
    expect(screen.getByText('S')).toBeTruthy();
  });

  it('offers to change the password and to log out from the account row', async () => {
    const user = userEvent.setup();
    render(<App />);

    await user.click(await screen.findByRole('button', { name: text.accountMenu }));

    expect(screen.getAllByRole('menuitem').map((item) => item.textContent)).toEqual(text.accountItems);
  });

  it('groups the history by the day of the last update', async () => {
    server.use(
      withConversations([
        conversation('just after midnight', daysAgo(0, 0, 1)),
        conversation('just before midnight', daysAgo(1, 23, 59)),
        conversation('two days', daysAgo(2)),
        conversation('seven days', daysAgo(7)),
        conversation('eight days', daysAgo(8)),
      ]),
    );
    render(<App />);

    const nav = await history('eight days');
    const [today, yesterday, week, older] = text.groups;
    expect(titlesIn(nav, today)).toEqual(['just after midnight']);
    expect(titlesIn(nav, yesterday)).toEqual(['just before midnight']);
    expect(titlesIn(nav, week)).toEqual(['two days', 'seven days']);
    expect(titlesIn(nav, older)).toEqual(['eight days']);
  });

  it('leaves out the groups without a Conversation', async () => {
    server.use(withConversations([conversation('old one', daysAgo(30))]));
    render(<App />);

    const nav = await history('old one');
    expect(within(nav).getAllByRole('list')).toHaveLength(1);
    for (const group of text.groups.slice(0, 3)) expect(within(nav).queryByText(group)).toBeNull();
  });

  const title = (name: string) => screen.findByRole('heading', { level: 1, name });

  it('has only the title and the Appearance toggle in the topbar', async () => {
    render(<App />);

    await title(text.chat);
    const topbar = screen.getByRole('banner');
    expect(within(topbar).getAllByRole('button').map((button) => button.getAttribute('aria-label'))).toEqual([
      text.appearance,
    ]);
    expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1);
    expect(screen.queryByRole('button', { name: text.language })).toBeNull();
  });

  it.each([
    ['light', false, 'dark'],
    ['dark', true, 'light'],
  ])('toggles the Appearance away from a %s OS, and back', async (os, dark, other) => {
    setViewport({ width: 1280, dark });
    const user = userEvent.setup();
    render(<App />);
    const toggle = await screen.findByRole('button', { name: text.appearance });

    await user.click(toggle);
    expect(document.documentElement.classList.contains(other)).toBe(true);
    expect(localStorage.getItem('mui-mode')).toBe(other);

    await user.click(toggle);
    expect(document.documentElement.classList.contains(os)).toBe(true);
    expect(localStorage.getItem('mui-mode')).toBe(os);
  });

  it('names the page in the topbar', async () => {
    const user = userEvent.setup();
    render(<App />);

    await user.click(await screen.findByRole('link', { name: text.expenses }));

    expect(await within(screen.getByRole('banner')).findByRole('heading', { level: 1, name: text.expenses })).toBeTruthy();
  });

  it('shows the title of the open Conversation, found on a later page too', async () => {
    const recent = conversation('recent talk', daysAgo(0));
    const old = conversation('an old talk', daysAgo(30));
    server.use(
      http.get(apiUrl('/conversations'), ({ request }) => {
        const page = Number(new URL(request.url).searchParams.get('page'));
        return paged([page === 1 ? recent : old], page, 2);
      }),
      http.get(apiUrl('/conversations/:id/messages'), () => paged([])),
    );
    await router.navigate(`/chat/${old.id}`);
    render(<App />);

    expect(await title('an old talk')).toBeTruthy();
    const nav = screen.getByRole('navigation', { name: text.history });
    expect(within(nav).getByRole('link', { name: 'an old talk' }).getAttribute('aria-current')).toBe('page');
  });

  it('calls a Conversation without a title a new chat', async () => {
    const untitled = { ...conversation('', daysAgo(0)), title: undefined };
    server.use(withConversations([untitled]), http.get(apiUrl('/conversations/:id/messages'), () => success([])));
    await router.navigate(`/chat/${untitled.id}`);
    render(<App />);

    expect(await title(text.newChat)).toBeTruthy();
  });

  it('names no Conversation when the history cannot be loaded', async () => {
    server.use(
      http.get(apiUrl('/conversations'), () => failure(500, 'INTERNAL_ERROR', 'server is down')),
      http.get(apiUrl('/conversations/:id/messages'), () => paged([])),
    );
    // Never listed, so that no cache of an earlier test holds it.
    await router.navigate(`/chat/${crypto.randomUUID()}`);
    render(<App />);

    await screen.findByText('server is down');
    expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('');
  });

  it('keeps the sidebar in a drawer below 1024px', async () => {
    setViewport({ width: 1023, dark: false });
    render(<App />);

    await title(text.chat);
    expect(screen.queryByText(text.subtitle)).toBeNull();
  });
});
