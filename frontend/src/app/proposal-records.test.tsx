import { render, screen, within } from '@testing-library/react';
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
    edit: 'แก้ไข',
    pending: 'รอยืนยัน',
    incomeType: 'รายรับ',
    saved: 'บันทึกแล้ว',
    save: 'บันทึก',
    name: 'ชื่อรายการ',
    labelName: 'ชื่อ',
    amount: 'จำนวนเงิน',
    count: 'จำนวนงวด',
    noEnd: 'ไม่มีกำหนด',
    actual: 'ยอดจริง',
    paid: 'จ่ายแล้ว: Electricity',
    paidStatus: 'จ่ายแล้ว',
    month: 'ธันวาคม',
    estimate: /ใช้ยอดประมาณ.*900\.00/,
    titles: {
      fixedCost: 'แก้ไข Fixed cost',
      newFixedCost: 'เพิ่ม Fixed cost',
      income: 'แก้ไขรายรับ',
      occurrence: 'แก้ไขงวดของ Fixed cost',
      paymentMethod: 'เพิ่มวิธีชำระเงิน',
      renamePaymentMethod: 'แก้ไขวิธีชำระเงิน',
    },
  },
  en: {
    edit: 'Edit',
    pending: 'Awaiting confirmation',
    incomeType: 'Income',
    saved: 'Saved',
    save: 'Save',
    name: 'Name',
    labelName: 'Name',
    amount: 'Amount',
    count: 'Installment count',
    noEnd: 'No end',
    actual: 'Actual amount',
    paid: 'Paid: Electricity',
    paidStatus: 'Paid',
    month: 'December',
    estimate: /Use the estimate.*900\.00/,
    titles: {
      fixedCost: 'Edit Fixed cost',
      newFixedCost: 'Add Fixed cost',
      income: 'Edit Income',
      occurrence: 'Edit Occurrence',
      paymentMethod: 'Add Payment Method',
      renamePaymentMethod: 'Edit Payment Method',
    },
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

const pending = { status: 'pending', requiresSecondConfirmation: false } as const;

const newFixedCost: Proposal = {
  ...pending,
  id: 'p1',
  entity: 'fixedCost',
  action: 'create',
  after: { name: 'Loan', amount: '400.00', installmentCount: 10 },
};

const fixedCost: Proposal = {
  ...pending,
  id: 'p2',
  entity: 'fixedCost',
  action: 'update',
  targets: [{ id: 'f2', before: { name: 'Rent', amount: '5000.00', installmentCount: 12 } }],
  after: { name: 'Rent', amount: '5500.00' },
};

const income: Proposal = {
  ...pending,
  id: 'p3',
  entity: 'income',
  action: 'update',
  targets: [{ id: 'i1', before: { name: 'Salary', amount: '30000.00' } }],
  after: { name: 'Salary', amount: '32000.00' },
};

const occurrence: Proposal = {
  ...pending,
  id: 'p4',
  entity: 'occurrence',
  action: 'update',
  targets: [
    { id: 'f1:2026-12', before: { name: 'Electricity', month: '2026-12', estimatedAmount: '900.00', paid: false } },
  ],
  after: { actualAmount: '1020.50', paid: true },
};

const paymentMethod: Proposal = {
  ...pending,
  id: 'p5',
  entity: 'paymentMethod',
  action: 'create',
  after: { name: 'Cash' },
};

describe.each(['th', 'en'] as const)('Proposal cards of other records in %s', (language) => {
  const text = TEXT[language];
  let cards: Proposal[];
  let resolved: unknown[];
  let conversation: string;

  beforeEach(async () => {
    resolved = [];
    conversation = crypto.randomUUID();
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
      http.post(apiUrl('/proposals/:id/confirm'), async ({ request }) => {
        const raw = await request.text();
        resolved.push(raw ? JSON.parse(raw) : undefined);
        cards = [{ ...cards[0], status: 'confirmed' }];
        return success(cards[0]);
      }),
    );
    await router.navigate(`/chat/${conversation}`);
  });

  async function show(card: Proposal, title: string) {
    cards = [card];
    const user = userEvent.setup();
    render(<App />);
    return { user, group: await screen.findByRole('group', { name: title }) };
  }

  async function openForm(user: ReturnType<typeof userEvent.setup>) {
    await user.click(screen.getByRole('button', { name: text.edit }));
    return screen.findByRole('dialog');
  }

  const field = (dialog: HTMLElement, label: string) =>
    within(dialog).getByRole<HTMLInputElement>('textbox', { name: new RegExp(`^${label}`) });

  async function save(user: ReturnType<typeof userEvent.setup>, dialog: HTMLElement) {
    await user.click(within(dialog).getByRole('button', { name: text.save }));
    expect(await screen.findByText(text.saved)).toBeTruthy();
  }

  it('shows a new Fixed cost and confirms it from its prefilled form', async () => {
    const { user, group } = await show(newFixedCost, text.titles.newFixedCost);
    expect(within(group).getByText('Loan')).toBeTruthy();
    expect(within(group).getByText(/400\.00/)).toBeTruthy();
    expect(within(group).getByText('10')).toBeTruthy();

    const dialog = await openForm(user);
    expect(field(dialog, text.name).value).toBe('Loan');
    expect(field(dialog, text.amount).value).toBe('400.00');
    expect(field(dialog, text.count).value).toBe('10');
    await save(user, dialog);
    expect(resolved).toEqual([{ after: { name: 'Loan', amount: '400.00', installmentCount: 10 } }]);
  });

  it('shows what a change to a Fixed cost replaces', async () => {
    const { user, group } = await show(fixedCost, text.titles.fixedCost);
    expect(within(group).getByText(/5,000\.00/).closest('del')).toBeTruthy();
    expect(within(group).getByText(/5,500\.00/).closest('del')).toBeNull();
    expect(within(group).getByText('12').closest('del')).toBeTruthy();
    expect(within(group).getByText(text.noEnd)).toBeTruthy();

    const dialog = await openForm(user);
    expect(field(dialog, text.count).value).toBe('');
    await save(user, dialog);
    expect(resolved).toEqual([{ after: { name: 'Rent', amount: '5500.00', installmentCount: null } }]);
  });

  it('shows an Income change and confirms what the form holds', async () => {
    const { user, group } = await show(income, text.titles.income);
    expect(within(group).getByText(/30,000\.00/).closest('del')).toBeTruthy();
    expect(within(group).getByText(text.pending)).toBeTruthy();
    expect(within(group).getByText(text.incomeType)).toBeTruthy();

    const dialog = await openForm(user);
    const amount = field(dialog, text.amount);
    expect(amount.value).toBe('32000.00');
    await user.clear(amount);
    await user.type(amount, '33000');
    await save(user, dialog);
    expect(resolved).toEqual([{ after: { name: 'Salary', amount: '33000' } }]);
  });

  it('shows an Occurrence with its Month and confirms what the form holds', async () => {
    const { user, group } = await show(occurrence, text.titles.occurrence);
    expect(within(group).getByText('Electricity')).toBeTruthy();
    expect(within(group).getByText(new RegExp(text.month))).toBeTruthy();
    expect(within(group).getByText(text.estimate).closest('del')).toBeTruthy();
    expect(within(group).getByText(/^[^(]*900\.00$/)).toBeTruthy();
    expect(within(group).getByText(/1,020\.50/).closest('del')).toBeNull();
    expect(within(group).getByText(text.paidStatus)).toBeTruthy();

    const dialog = await openForm(user);
    const amount = field(dialog, text.actual);
    expect(amount.value).toBe('1020.50');
    const paid = within(dialog).getByRole<HTMLInputElement>('checkbox', { name: text.paid });
    expect(paid.checked).toBe(true);
    await user.clear(amount);
    await user.click(paid);
    await save(user, dialog);
    expect(resolved).toEqual([{ after: { actualAmount: null, paid: false } }]);
  });

  it('shows a new Payment Method and confirms the name in the form', async () => {
    const { user, group } = await show(paymentMethod, text.titles.paymentMethod);
    expect(within(group).getByText('Cash')).toBeTruthy();

    const dialog = await openForm(user);
    const name = field(dialog, text.labelName);
    expect(name.value).toBe('Cash');
    await user.type(name, ' box');
    await save(user, dialog);
    expect(resolved).toEqual([{ after: { name: 'Cash box' } }]);
  });

  it('shows a Payment Method rename and confirms the name in the form', async () => {
    const rename: Proposal = {
      ...paymentMethod,
      id: 'p6',
      action: 'update',
      targets: [{ id: 'm1', before: { name: 'Cash' } }],
      after: { name: 'Wallet' },
    };
    const { user, group } = await show(rename, text.titles.renamePaymentMethod);
    expect(within(group).getByText('Cash').closest('del')).toBeTruthy();

    const dialog = await openForm(user);
    expect(field(dialog, text.labelName).value).toBe('Wallet');
    await save(user, dialog);
    expect(resolved).toEqual([{ after: { name: 'Wallet' } }]);
  });
});
