import { render, screen, waitForElementToBeRemoved, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { apiUrl, loggedIn, success } from '../test/api';
import type { Proposal } from '../types/chat';
import { App } from './App';
import './i18n';
import { router } from './router';

const server = setupServer();
beforeAll(() => {
  server.listen({ onUnhandledFrame: 'error' });
  // jsdom has none.
  Element.prototype.scrollIntoView = () => Promise.resolve();
});
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

const TEXT = {
  th: {
    title: 'ลบรายจ่าย',
    occurrenceTitle: 'ล้างข้อมูลงวดของ Fixed cost',
    remove: 'ลบ',
    cancel: 'ยกเลิก',
    confirm: 'ยืนยันการลบ',
    warning: 'ต้องการลบรายการนี้จริงหรือไม่? การลบไม่สามารถย้อนกลับได้',
    pending: 'รอยืนยัน',
    deleted: 'ลบแล้ว',
    cancelled: 'ยกเลิกแล้ว',
  },
  en: {
    title: 'Delete Expense',
    occurrenceTitle: 'Clear Occurrence record',
    remove: 'Delete',
    cancel: 'Cancel',
    confirm: 'Confirm delete',
    warning: 'Do you really want to delete this? It cannot be undone.',
    pending: 'Awaiting confirmation',
    deleted: 'Deleted',
    cancelled: 'Cancelled',
  },
};

const paged = (data: unknown[]) =>
  HttpResponse.json({
    status: 200,
    code: 'SUCCESS',
    message: 'OK',
    data,
    meta: { page: 1, pageSize: 100, totalItems: data.length, totalPages: Math.ceil(data.length / 100) },
    traceId: 't',
  });

const pending = { action: 'delete', status: 'pending', requiresSecondConfirmation: true } as const;

const expenses: Proposal = {
  ...pending,
  id: 'p1',
  entity: 'expense',
  targets: [
    { id: 'e1', before: { name: 'Coffee', amount: '65.00', date: '2026-12-01', paid: false } },
    { id: 'e2', before: { name: 'Rice', amount: '50.00', date: '2026-12-02', paid: false } },
  ],
};

const occurrence: Proposal = {
  ...pending,
  id: 'p2',
  entity: 'occurrence',
  targets: [
    {
      id: 'f1:2026-12',
      before: { name: 'Electricity', month: '2026-12', estimatedAmount: '900.00', actualAmount: '1020.50', paid: true },
    },
  ],
};

describe.each(['th', 'en'] as const)('Delete cards in %s', (language) => {
  const text = TEXT[language];
  let cards: Proposal[];
  let sent: { decision: string; body: unknown }[];

  beforeEach(async () => {
    sent = [];
    await i18n.changeLanguage(language);
    server.use(
      loggedIn,
      http.get(apiUrl('/consent'), () => success({ currentVersion: '1', accepted: true })),
      http.get(apiUrl('/llm-settings'), () =>
        success({ provider: 'openaiCompatible', baseUrl: 'http://localhost/v1', model: 'm', hasApiKey: false }),
      ),
      http.get(apiUrl('/categories'), () => paged([])),
      http.get(apiUrl('/payment-methods'), () => paged([])),
      http.get(apiUrl('/conversations'), () => paged([])),
      http.get(apiUrl('/conversations/:id/messages'), () =>
        paged([{ id: 'm1', role: 'assistant', content: '', proposals: cards, createdAt: '2026-12-11T03:00:00Z' }]),
      ),
      http.post(apiUrl('/proposals/:id/:decision'), async ({ request, params }) => {
        const raw = await request.text();
        const decision = String(params.decision);
        sent.push({ decision, body: raw ? JSON.parse(raw) : undefined });
        cards = [{ ...cards[0], status: decision === 'confirm' ? 'confirmed' : 'cancelled' }];
        return success(cards[0]);
      }),
    );
    await router.navigate(`/chat/${crypto.randomUUID()}`);
  });

  async function show(card: Proposal, title: string) {
    cards = [card];
    const user = userEvent.setup();
    render(<App />);
    return { user, group: await screen.findByRole('group', { name: title }) };
  }

  const button = (within_: HTMLElement, name: string) => within(within_).getByRole('button', { name });

  it('lists every record and deletes them after the second confirmation', async () => {
    const { user, group } = await show(expenses, text.title);
    expect(within(group).getAllByRole('listitem')).toHaveLength(2);
    expect(within(group).getByText('Coffee')).toBeTruthy();
    expect(within(group).getByText(/65\.00/)).toBeTruthy();
    expect(within(group).getByText('Rice')).toBeTruthy();
    expect(button(group, text.cancel)).toBeTruthy();
    expect(within(group).getByText(text.pending)).toBeTruthy();

    await user.click(button(group, text.remove));
    const dialog = await screen.findByRole('dialog');
    expect(within(dialog).getByText(text.warning)).toBeTruthy();
    expect(sent).toEqual([]);

    await user.click(button(dialog, text.confirm));
    expect(await screen.findByText(text.deleted)).toBeTruthy();
    expect(sent).toEqual([{ decision: 'confirm', body: { secondConfirmation: true } }]);
    expect(within(group).queryByText(text.pending)).toBeNull();
    expect(within(group).queryByRole('button')).toBeNull();
  });

  it('deletes nothing when the second dialog is closed, and cancels the card', async () => {
    const { user, group } = await show(expenses, text.title);
    await user.click(button(group, text.remove));
    const dialog = await screen.findByRole('dialog');
    await user.click(button(dialog, text.cancel));
    await waitForElementToBeRemoved(dialog);
    expect(sent).toEqual([]);

    await user.click(button(group, text.cancel));
    expect(await screen.findByText(text.cancelled)).toBeTruthy();
    expect(sent).toEqual([{ decision: 'cancel', body: undefined }]);
  });

  it('shows what clearing an Occurrence removes', async () => {
    const { group } = await show(occurrence, text.occurrenceTitle);
    expect(within(group).getByText('Electricity')).toBeTruthy();
    expect(within(group).getByText(/1,020\.50/)).toBeTruthy();
  });
});
