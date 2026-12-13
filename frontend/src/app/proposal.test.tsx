import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { apiUrl, failure, loggedIn, success } from '../test/api';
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
    input: 'พิมพ์ข้อความ',
    confirm: 'ยืนยัน',
    edit: 'แก้ไข',
    cancel: 'ยกเลิก',
    pending: 'รอยืนยัน',
    type: 'ประเภท',
    expense: 'รายจ่าย',
    saved: 'บันทึกแล้ว',
    cancelled: 'ยกเลิกแล้ว',
    newCategory: 'หมวดใหม่: เครื่องดื่ม',
    save: 'บันทึก',
    amount: 'จำนวนเงิน',
    name: 'ชื่อ',
    category: 'หมวดหมู่',
  },
  en: {
    input: 'Type a message',
    confirm: 'Confirm',
    edit: 'Edit',
    cancel: 'Cancel',
    pending: 'Awaiting confirmation',
    type: 'Type',
    expense: 'Expense',
    saved: 'Saved',
    cancelled: 'Cancelled',
    newCategory: 'New category: เครื่องดื่ม',
    save: 'Save',
    amount: 'Amount',
    name: 'Name',
    category: 'Category',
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

const create: Proposal = {
  id: 'p1',
  entity: 'expense',
  action: 'create',
  status: 'pending',
  requiresSecondConfirmation: false,
  after: { name: 'Coffee', amount: '65.00', date: '2026-12-11', paid: false },
  newCategory: { name: 'เครื่องดื่ม' },
};

const update: Proposal = {
  id: 'p2',
  entity: 'expense',
  action: 'update',
  status: 'pending',
  requiresSecondConfirmation: false,
  targets: [
    {
      id: 'e1',
      before: { name: 'Rice', amount: '50.00', date: '2026-12-10', category: { id: 'c1', name: 'Food' }, paid: false },
    },
  ],
  after: { name: 'Rice', amount: '70.00', date: '2026-12-10', categoryId: 'c1', paid: false },
};

describe.each(['th', 'en'] as const)('Proposal cards in %s', (language) => {
  const text = TEXT[language];
  let cards: Proposal[];
  let resolved: { path: string; body: unknown }[];
  let refuse: boolean;
  // The app keeps its cache between renders, so every test has a Conversation of its own.
  let conversation: string;

  beforeEach(async () => {
    cards = [create];
    resolved = [];
    refuse = false;
    conversation = crypto.randomUUID();
    await i18n.changeLanguage(language);
    server.use(
      loggedIn,
      http.get(apiUrl('/consent'), () => success({ currentVersion: '1', accepted: true })),
      http.get(apiUrl('/llm-settings'), () =>
        success({ provider: 'openaiCompatible', baseUrl: 'http://localhost/v1', model: 'm', hasApiKey: false }),
      ),
      http.get(apiUrl('/categories'), () => paged([{ id: 'c1', name: 'Food' }])),
      http.get(apiUrl('/payment-methods'), () => paged([])),
      http.get(apiUrl('/conversations'), () => paged([])),
      http.get(apiUrl('/conversations/:id/messages'), () =>
        paged([{ id: 'm1', role: 'assistant', content: '', proposals: cards, createdAt: '2026-12-11T03:00:00Z' }]),
      ),
      http.post(apiUrl('/proposals/:id/:verb'), async ({ request, params }) => {
        const raw = await request.text();
        resolved.push({ path: `${String(params.id)}/${String(params.verb)}`, body: raw ? JSON.parse(raw) : undefined });
        if (refuse) return failure(422, 'BUSINESS_RULE_VIOLATION', 'gone');
        const card = cards.find((c) => c.id === params.id)!;
        cards = [{ ...card, status: params.verb === 'confirm' ? 'confirmed' : 'cancelled' }];
        return success(cards[0]);
      }),
    );
    await router.navigate(`/chat/${conversation}`);
  });

  async function open() {
    const user = userEvent.setup();
    render(<App />);
    await screen.findByRole('textbox', { name: text.input });
    return user;
  }

  const button = (name: string) => screen.queryByRole('button', { name });

  it('shows a new Category and saves on confirm, after which nothing can be clicked', async () => {
    const user = await open();

    expect(await screen.findByText(text.newCategory)).toBeTruthy();
    expect(screen.getByText('Coffee')).toBeTruthy();
    expect(screen.getByText(text.pending)).toBeTruthy();
    expect(screen.getByText(text.type).nextElementSibling?.textContent).toBe(text.expense);
    await user.click(screen.getByRole('button', { name: text.confirm }));

    expect(await screen.findByText(text.saved)).toBeTruthy();
    expect(resolved).toEqual([{ path: 'p1/confirm', body: undefined }]);
    expect(screen.queryByText(text.pending)).toBeNull();
    expect(button(text.confirm)).toBeNull();
    expect(button(text.edit)).toBeNull();
    expect(button(text.cancel)).toBeNull();
  });

  it('shows old values struck through beside new ones, and cancels', async () => {
    cards = [update];
    const user = await open();

    const old = await screen.findByText(/50\.00/);
    expect(old.closest('del')).toBeTruthy();
    expect(screen.getByText(/70\.00/).closest('del')).toBeNull();
    // What stays the same is not struck through.
    expect(screen.getByText('Rice').closest('del')).toBeNull();

    await user.click(screen.getByRole('button', { name: text.cancel }));

    expect(await screen.findByText(text.cancelled)).toBeTruthy();
    expect(resolved).toEqual([{ path: 'p2/cancel', body: undefined }]);
    expect(button(text.confirm)).toBeNull();
  });

  it('confirms what the User changed in the prefilled form', async () => {
    const user = await open();

    await user.click(await screen.findByRole('button', { name: text.edit }));
    const dialog = await screen.findByRole('dialog');
    const amount = within(dialog).getByRole<HTMLInputElement>('textbox', { name: new RegExp(text.amount) });
    expect(amount.value).toBe('65.00');
    expect(within(dialog).getByText(text.newCategory)).toBeTruthy();
    await user.clear(amount);
    await user.type(amount, '80');
    await user.click(within(dialog).getByRole('button', { name: text.save }));

    expect(await screen.findByText(text.saved)).toBeTruthy();
    expect(resolved).toEqual([
      {
        path: 'p1/confirm',
        body: {
          after: {
            name: 'Coffee',
            amount: '80',
            date: '2026-12-11',
            categoryId: null,
            paymentMethodId: null,
            paid: false,
            note: null,
          },
          newCategory: { name: 'เครื่องดื่ม' },
        },
      },
    ]);
  });

  it('keeps a refused card pending and says why', async () => {
    refuse = true;
    const user = await open();

    await user.click(await screen.findByRole('button', { name: text.confirm }));

    expect(await screen.findByText('gone')).toBeTruthy();
    await waitFor(() => expect(screen.getByRole<HTMLButtonElement>('button', { name: text.confirm }).disabled).toBe(false));
  });

  it('renames a Category from the card', async () => {
    cards = [
      {
        id: 'p3',
        entity: 'category',
        action: 'update',
        status: 'pending',
        requiresSecondConfirmation: false,
        targets: [{ id: 'c1', before: { name: 'Food' } }],
        after: { name: 'Meals' },
      },
    ];
    const user = await open();

    expect((await screen.findByText('Food')).closest('del')).toBeTruthy();
    await user.click(screen.getByRole('button', { name: text.edit }));
    const dialog = await screen.findByRole('dialog');
    const name = within(dialog).getByRole<HTMLInputElement>('textbox');
    expect(name.value).toBe('Meals');
    await user.type(name, ' out');
    await user.click(within(dialog).getByRole('button', { name: text.save }));

    expect(await screen.findByText(text.saved)).toBeTruthy();
    expect(resolved).toEqual([{ path: 'p3/confirm', body: { after: { name: 'Meals out' } } }]);
  });
});
