import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { apiUrl, loggedIn, success, shell } from '../test/api';
import type { Recurring } from '../types/recurring';
import { App } from './App';
import './i18n';
import { router } from './router';

const server = setupServer(...shell);
beforeAll(() => server.listen({ onUnhandledFrame: 'error' }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

const TEXT = {
  th: {
    manage: 'จัดการ',
    tab: 'Fixed cost',
    add: 'เพิ่ม Fixed cost',
    empty: 'ยังไม่มี Fixed cost',
    amount: '฿400.00',
    remaining: 'เหลือ 10 งวด',
    terms: ['จำนวนเงิน', 'จำนวนงวด'],
    on: 'ใช้งานอยู่',
    off: 'ปิดอยู่',
    name: 'ชื่อรายการ',
    money: 'จำนวนเงิน',
    count: 'จำนวนงวด (ไม่บังคับ)',
    badCount: 'กรุณากรอกจำนวนงวดเป็นจำนวนเต็ม 1 ถึง 600',
    category: 'หมวดหมู่',
    paymentMethod: 'วิธีชำระเงิน',
    noCategory: 'ไม่มีหมวด',
    save: 'บันทึก',
    cancel: 'ยกเลิก',
    active: (name: string) => `ใช้งาน ${name}`,
    edit: (name: string) => `แก้ไข ${name}`,
    remove: (name: string) => `ลบ ${name}`,
    confirmRemove: 'ลบ',
  },
  en: {
    manage: 'Manage',
    tab: 'Fixed cost',
    add: 'Add Fixed cost',
    empty: 'No Fixed cost yet',
    amount: 'THB 400.00',
    remaining: 'Installments left: 10',
    terms: ['Amount', 'Installments'],
    on: 'Active',
    off: 'Inactive',
    name: 'Name',
    money: 'Amount',
    count: 'Installment count (optional)',
    badCount: 'Enter a whole number of installments from 1 to 600',
    category: 'Category',
    paymentMethod: 'Payment Method',
    noCategory: 'No category',
    save: 'Save',
    cancel: 'Cancel',
    active: (name: string) => `Active: ${name}`,
    edit: (name: string) => `Edit ${name}`,
    remove: (name: string) => `Delete ${name}`,
    confirmRemove: 'Delete',
  },
};

function paged(data: unknown[]) {
  return HttpResponse.json({
    status: 200,
    code: 'SUCCESS',
    message: 'OK',
    data,
    meta: { page: 1, pageSize: 20, totalItems: data.length, totalPages: 1 },
    traceId: 't',
  });
}

const NETFLIX: Recurring = { id: 'f1', name: 'Netflix', amount: '400.00', active: true };
const FOOD = { id: 'c1', name: 'Food' };
const CASH = { id: 'p1', name: 'Cash' };
const LOAN: Recurring = { id: 'f2', name: 'Loan', amount: '400.00', active: true, installmentCount: 10, installmentsRemaining: 10 };

describe.each(['th', 'en'] as const)('Fixed cost in %s', (language) => {
  const text = TEXT[language];
  let fixedCosts: Recurring[];
  let sent: unknown[];

  beforeEach(async () => {
    fixedCosts = [NETFLIX];
    sent = [];
    await i18n.changeLanguage(language);
    server.use(
      loggedIn,
      http.get(apiUrl('/categories'), () => paged([FOOD])),
      http.get(apiUrl('/payment-methods'), () => paged([CASH])),
      http.get(apiUrl('/fixed-costs'), () => paged(fixedCosts)),
      http.post(apiUrl('/fixed-costs'), async ({ request }) => {
        const body = (await request.json()) as { name: string; amount: string };
        sent.push({ method: 'POST', body });
        fixedCosts = [...fixedCosts, { id: 'f3', active: true, name: body.name, amount: body.amount }];
        return success(fixedCosts.at(-1));
      }),
      http.patch(apiUrl('/fixed-costs/:id'), async ({ request }) => {
        sent.push({ method: 'PATCH', body: await request.json() });
        return success(LOAN);
      }),
      http.put(apiUrl('/fixed-costs/f1/active'), async ({ request }) => {
        const body = (await request.json()) as { active: boolean };
        sent.push({ method: 'PUT', body });
        fixedCosts = [{ ...NETFLIX, ...body }];
        return success(fixedCosts[0]);
      }),
      http.delete(apiUrl('/fixed-costs/f1'), () => {
        sent.push({ method: 'DELETE' });
        fixedCosts = [];
        return success();
      }),
    );
    await router.navigate('/');
  });

  async function openTab() {
    const user = userEvent.setup();
    render(<App />);
    await user.click(await screen.findByRole('link', { name: text.manage }));
    await user.click(await screen.findByRole('tab', { name: text.tab }));
    return user;
  }

  const input = (label: string) => within(screen.getByRole('dialog')).getByLabelText(label, { selector: 'input' }) as HTMLInputElement;

  it('lists them with the amount and the installments left', async () => {
    fixedCosts = [NETFLIX, LOAN];
    await openTab();

    const netflix = (await screen.findByText('Netflix')).closest('li')!;
    expect(netflix.textContent!.replace(/\s/g, ' ')).toContain(text.amount);
    expect(netflix.textContent).not.toContain(text.remaining);
    expect(screen.getByText('Loan').closest('li')!.textContent).toContain(text.remaining);
  });

  it('shows each as label and value rows, with Active in a status pill', async () => {
    fixedCosts = [LOAN, { ...NETFLIX, active: false }];
    await openTab();

    const loan = (await screen.findByText('Loan')).closest('li')!;
    expect(within(loan).getAllByRole('term').map((term) => term.textContent)).toEqual(text.terms);
    expect(within(loan).getByTestId('status-pill').textContent).toBe(text.on);
    const netflix = screen.getByText('Netflix').closest('li')!;
    expect(within(netflix).getAllByRole('term')).toHaveLength(1);
    expect(within(netflix).getByTestId('status-pill').textContent).toBe(text.off);
  });

  it('adds one with no end, and one with a checked Installment Count', async () => {
    fixedCosts = [];
    const user = await openTab();
    expect(await screen.findByText(text.empty)).toBeTruthy();

    await user.click(screen.getByRole('button', { name: text.add }));
    await user.type(input(text.name), ' Rent ');
    await user.type(input(text.money), '500');
    await user.click(screen.getByRole('button', { name: text.save }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());

    await user.click(screen.getByRole('button', { name: text.add }));
    await user.type(input(text.name), 'Car');
    await user.type(input(text.money), '9000');
    for (const bad of ['0', '601', '1.5']) {
      await user.clear(input(text.count));
      await user.type(input(text.count), bad);
      await user.click(screen.getByRole('button', { name: text.save }));
      expect(screen.getByText(text.badCount)).toBeTruthy();
    }
    await user.clear(input(text.count));
    await user.type(input(text.count), '48');
    await user.click(screen.getByRole('button', { name: text.save }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());

    expect(sent).toEqual([
      { method: 'POST', body: { name: 'Rent', amount: '500', installmentCount: null, categoryId: null, paymentMethodId: null } },
      { method: 'POST', body: { name: 'Car', amount: '9000', installmentCount: 48, categoryId: null, paymentMethodId: null } },
    ]);
  });

  it('edits one, and can take its end away', async () => {
    fixedCosts = [LOAN];
    const user = await openTab();
    await user.click(await screen.findByRole('button', { name: text.edit('Loan') }));
    expect(input(text.count).value).toBe('10');

    await user.clear(input(text.count));
    await user.click(screen.getByRole('button', { name: text.save }));

    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(sent).toEqual([{ method: 'PATCH', body: { name: 'Loan', amount: '400.00', installmentCount: null, categoryId: null, paymentMethodId: null } },
    ]);
  });

  it('shows the Category and Payment Method of one that has them', async () => {
    fixedCosts = [{ ...NETFLIX, category: FOOD, paymentMethod: CASH }, LOAN];
    await openTab();

    const netflix = (await screen.findByText('Netflix')).closest('li')!;
    expect(within(netflix).getAllByRole('term').map((term) => term.textContent)).toContain(text.category);
    expect(netflix.textContent).toContain('Food');
    expect(netflix.textContent).toContain('Cash');
    expect(screen.getByText('Loan').closest('li')!.textContent).not.toContain('Food');
  });

  it('adds one with a Category and Payment Method', async () => {
    fixedCosts = [];
    const user = await openTab();
    await user.click(await screen.findByRole('button', { name: text.add }));
    await user.type(input(text.name), 'Gym');
    await user.type(input(text.money), '900');
    await user.click(screen.getByRole('combobox', { name: text.category }));
    await user.click(await screen.findByRole('option', { name: 'Food' }));
    await user.click(screen.getByRole('combobox', { name: text.paymentMethod }));
    await user.click(await screen.findByRole('option', { name: 'Cash' }));
    await user.click(screen.getByRole('button', { name: text.save }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());

    expect(sent).toEqual([
      { method: 'POST', body: { name: 'Gym', amount: '900', installmentCount: null, categoryId: 'c1', paymentMethodId: 'p1' } },
    ]);
  });

  it('edits one with them, and can clear the Category', async () => {
    fixedCosts = [{ ...LOAN, category: FOOD, paymentMethod: CASH }];
    const user = await openTab();
    await user.click(await screen.findByRole('button', { name: text.edit('Loan') }));
    expect(screen.getByRole('combobox', { name: text.category }).textContent).toBe('Food');
    expect(screen.getByRole('combobox', { name: text.paymentMethod }).textContent).toBe('Cash');

    await user.click(screen.getByRole('combobox', { name: text.category }));
    await user.click(await screen.findByRole('option', { name: text.noCategory }));
    await user.click(screen.getByRole('button', { name: text.save }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());

    expect(sent).toEqual([
      { method: 'PATCH', body: { name: 'Loan', amount: '400.00', installmentCount: 10, categoryId: null, paymentMethodId: 'p1' } },
    ]);
  });

  it('turns one off', async () => {
    const user = await openTab();

    await user.click(await screen.findByRole('switch', { name: text.active('Netflix') }));

    await waitFor(() => expect(screen.getByRole<HTMLInputElement>('switch', { name: text.active('Netflix') }).checked).toBe(false));
    expect(sent).toEqual([{ method: 'PUT', body: { active: false } }]);
    expect(screen.getByTestId('status-pill').textContent).toBe(text.off);
  });

  it('deletes only after a confirmation', async () => {
    const user = await openTab();

    await user.click(await screen.findByRole('button', { name: text.remove('Netflix') }));
    await user.click(screen.getByRole('button', { name: text.cancel }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(sent).toEqual([]);

    await user.click(screen.getByRole('button', { name: text.remove('Netflix') }));
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: text.confirmRemove }));
    expect(await screen.findByText(text.empty)).toBeTruthy();
    expect(sent).toEqual([{ method: 'DELETE' }]);
  });
});
