import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { apiUrl, failure, loggedIn, success, shell } from '../test/api';
import { setViewport } from '../test/viewport';
import type { Expense } from '../types/expense';
import type { Occurrence } from '../types/occurrence';
import { App } from './App';
import './i18n';
import { router } from './router';

const server = setupServer(...shell);
beforeAll(() => server.listen({ onUnhandledFrame: 'error' }));
afterEach(() => {
  server.resetHandlers();
  vi.useRealTimers();
});
afterAll(() => server.close());

const TEXT = {
  th: {
    nav: 'รายรับรายจ่าย',
    add: 'เพิ่มรายจ่าย',
    tabNew: 'รายการใหม่',
    tabFixedCost: 'จาก Fixed cost',
    month: 'เดือนของงวด',
    date: 'วันที่ของรายจ่าย',
    select: (name: string) => `บันทึก ${name}`,
    amount: (name: string) => `จำนวนเงินของ ${name}`,
    paidOf: (name: string) => `จ่ายแล้ว: ${name}`,
    installment: 'งวดที่ 3/12',
    empty: 'ไม่มี Fixed cost ที่ต้องบันทึกในเดือนนี้',
    save: 'บันทึก',
    badAmount: 'กรุณากรอกจำนวนเงินที่มากกว่า 0 และมีทศนิยมไม่เกิน 2 ตำแหน่ง',
    tag: 'Fixed cost',
    region: 'Fixed cost ของเดือนนี้',
  },
  en: {
    nav: 'Expenses',
    add: 'Add Expense',
    tabNew: 'New item',
    tabFixedCost: 'From Fixed cost',
    month: 'Month of the Fixed cost',
    date: 'Date of the Expense',
    select: (name: string) => `Record ${name}`,
    amount: (name: string) => `Amount of ${name}`,
    paidOf: (name: string) => `Paid: ${name}`,
    installment: 'Installment 3/12',
    empty: 'No Fixed cost to record this month',
    save: 'Save',
    badAmount: 'Enter an amount greater than 0 with at most 2 decimals',
    tag: 'Fixed cost',
    region: 'Fixed cost this month',
  },
};

const LOAN: Occurrence = {
  fixedCostId: 'f1',
  name: 'Loan',
  month: '2026-12',
  amount: '400.00',
  recorded: false,
  paid: false,
  installmentNumber: 3,
  installmentCount: 12,
};
const INTERNET: Occurrence = { fixedCostId: 'f2', name: 'Internet', month: '2026-12', amount: '599.00', recorded: false, paid: false };
const RENT: Occurrence = { fixedCostId: 'f3', name: 'Rent', month: '2026-12', amount: '5000.00', recorded: true, expenseId: 'e9', paid: true };

function paged(data: unknown[]) {
  return HttpResponse.json({
    status: 200,
    code: 'SUCCESS',
    message: 'OK',
    data,
    meta: { page: 1, pageSize: 100, totalItems: data.length, totalPages: 1, totalAmount: '0.00' },
    traceId: 't',
  });
}

const linked: Expense = {
  id: 'e9',
  name: 'Rent',
  amount: '5000.00',
  date: '2026-12-01',
  paid: true,
  occurrence: { fixedCostId: 'f3', month: '2026-12' },
  createdAt: '2026-12-01T00:00:00Z',
  updatedAt: '2026-12-01T00:00:00Z',
};

describe.each(['th', 'en'] as const)('recording Fixed costs from the Expenses page in %s', (language) => {
  const text = TEXT[language];
  let byMonth: Record<string, Occurrence[]>;
  let sent: unknown[];
  let asked: string[];
  let expenses: Expense[];

  beforeEach(async () => {
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(new Date(2026, 11, 12, 9, 0));
    byMonth = { '2026-12': [LOAN, INTERNET, RENT], '2027-01': [{ ...INTERNET, month: '2027-01' }] };
    sent = [];
    asked = [];
    expenses = [linked];
    await i18n.changeLanguage(language);
    server.use(
      loggedIn,
      http.get(apiUrl('/expenses'), () => paged(expenses)),
      http.get(apiUrl('/categories'), () => paged([])),
      http.get(apiUrl('/payment-methods'), () => paged([])),
      http.get(apiUrl('/months/:month/summary'), ({ params }) =>
        success({ month: params.month, income: '0.00', expense: '0.00', spending: '0.00', leftover: '0.00', fixedCostUnrecorded: '0.00' }),
      ),
      http.get(apiUrl('/months/:month/occurrences'), ({ params }) => {
        asked.push(String(params.month));
        return paged(byMonth[String(params.month)] ?? []);
      }),
      http.post(apiUrl('/expenses/from-occurrences'), async ({ request }) => {
        sent.push(await request.json());
        return success([]);
      }),
    );
    await router.navigate('/expenses');
  });

  async function openTab() {
    const user = userEvent.setup();
    render(<App />);
    await user.click(await screen.findByRole('button', { name: text.add }));
    await user.click(screen.getByRole('tab', { name: text.tabFixedCost }));
    return { user, dialog: within(screen.getByRole('dialog')) };
  }

  it('has no checklist on the page, and tags the Expense that records a Fixed cost', async () => {
    render(<App />);
    expect(await screen.findByText('Rent')).toBeTruthy();
    expect(screen.queryByRole('region', { name: text.region })).toBeNull();
    expect(within(screen.getByRole('cell', { name: /Rent/ })).getByText(text.tag)).toBeTruthy();
  });

  it('tags the Expense on a phone card too', async () => {
    setViewport({ width: 390, dark: false });
    const user = userEvent.setup();
    render(<App />);
    await user.click(await screen.findByRole('button', { name: /เปิดเมนู|Open menu/ }));
    await user.click(screen.getByRole('link', { name: text.nav }));
    const card = (await screen.findByText('Rent')).closest('article')!;
    expect(within(card).getByText(text.tag)).toBeTruthy();
    setViewport({ width: 1280, dark: false });
  });

  it('only adds a new Expense by hand on the first tab, and has no tabs when editing', async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.click(await screen.findByRole('button', { name: text.add }));
    const dialog = within(screen.getByRole('dialog'));
    expect(dialog.getByRole('tab', { name: text.tabNew }).getAttribute('aria-selected')).toBe('true');
    expect(dialog.getByRole('textbox', { name: /^(Name|ชื่อรายการ)/ })).toBeTruthy();
    await user.click(dialog.getByRole('button', { name: /ยกเลิก|Cancel/ }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());

    await user.click(await screen.findByRole('button', { name: /^(แก้ไข|Edit) Rent/ }));
    expect(within(screen.getByRole('dialog')).queryByRole('tab')).toBeNull();
  });

  it("lists the Month's unrecorded Occurrences with their defaults", async () => {
    const { dialog } = await openTab();

    expect((dialog.getByLabelText(text.month) as HTMLInputElement).value).toBe('2026-12');
    expect((dialog.getByLabelText(text.date) as HTMLInputElement).value).toBe('2026-12-12');
    await dialog.findByText('Loan');
    expect(dialog.getByText(text.installment)).toBeTruthy();
    // A recorded one is not offered again.
    expect(dialog.queryByText('Rent')).toBeNull();
    expect((dialog.getByLabelText(text.amount('Loan')) as HTMLInputElement).value).toBe('400.00');
    expect((dialog.getByRole('checkbox', { name: text.paidOf('Loan') }) as HTMLInputElement).checked).toBe(true);
    expect((dialog.getByRole('checkbox', { name: text.select('Loan') }) as HTMLInputElement).checked).toBe(false);
    // Nothing is chosen, so there is nothing to save.
    expect((dialog.getByRole('button', { name: text.save }) as HTMLButtonElement).disabled).toBe(true);
  });

  it('saves the ticked ones at once, with their amounts, paid ticks and the two dates', async () => {
    const { user, dialog } = await openTab();
    await dialog.findByText('Loan');

    fireEvent.change(dialog.getByLabelText(text.date), { target: { value: '2026-12-30' } });
    await user.click(dialog.getByRole('checkbox', { name: text.select('Loan') }));
    await user.click(dialog.getByRole('checkbox', { name: text.select('Internet') }));
    const amount = dialog.getByLabelText(text.amount('Loan'));
    await user.clear(amount);
    await user.type(amount, ' 410.50 ');
    await user.click(dialog.getByRole('checkbox', { name: text.paidOf('Internet') }));
    await user.click(dialog.getByRole('button', { name: text.save }));

    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(sent).toEqual([
      {
        month: '2026-12',
        date: '2026-12-30',
        items: [
          { fixedCostId: 'f1', amount: '410.50', paid: true },
          { fixedCostId: 'f2', amount: '599.00', paid: false },
        ],
      },
    ]);
  });

  it('picks another Month for the Occurrences, and shows the empty state', async () => {
    const { user, dialog } = await openTab();
    await dialog.findByText('Loan');
    await user.click(dialog.getByRole('checkbox', { name: text.select('Loan') }));

    fireEvent.change(dialog.getByLabelText(text.month), { target: { value: '2027-01' } });
    await dialog.findByText('Internet');
    expect(asked).toContain('2027-01');
    expect(dialog.queryByText('Loan')).toBeNull();

    fireEvent.change(dialog.getByLabelText(text.month), { target: { value: '2027-02' } });
    expect(await dialog.findByText(text.empty)).toBeTruthy();
    expect((dialog.getByRole('button', { name: text.save }) as HTMLButtonElement).disabled).toBe(true);
  });

  it('checks the amount of a ticked row before sending', async () => {
    const { user, dialog } = await openTab();
    await dialog.findByText('Loan');
    await user.click(dialog.getByRole('checkbox', { name: text.select('Loan') }));
    const amount = dialog.getByLabelText(text.amount('Loan'));
    await user.clear(amount);
    await user.type(amount, '0');
    await user.click(dialog.getByRole('button', { name: text.save }));

    expect(await dialog.findByText(text.badAmount)).toBeTruthy();
    expect(sent).toEqual([]);
  });

  it('shows what the server refused, and keeps the form open', async () => {
    server.use(http.post(apiUrl('/expenses/from-occurrences'), () => failure(409, 'CONFLICT', 'Already recorded')));
    const { user, dialog } = await openTab();
    await dialog.findByText('Loan');
    await user.click(dialog.getByRole('checkbox', { name: text.select('Loan') }));
    await user.click(dialog.getByRole('button', { name: text.save }));

    expect((await dialog.findByRole('alert')).textContent).toContain('Already recorded');
    expect(screen.getByRole('dialog')).toBeTruthy();
  });

  it('shows a refused amount under its own row', async () => {
    server.use(
      http.post(apiUrl('/expenses/from-occurrences'), () =>
        failure(400, 'VALIDATION_ERROR', 'Invalid', [{ field: 'items[1].amount', message: 'Too large' }]),
      ),
    );
    const { user, dialog } = await openTab();
    await dialog.findByText('Loan');
    await user.click(dialog.getByRole('checkbox', { name: text.select('Loan') }));
    await user.click(dialog.getByRole('checkbox', { name: text.select('Internet') }));
    await user.click(dialog.getByRole('button', { name: text.save }));

    const field = await dialog.findByLabelText(text.amount('Internet'));
    await waitFor(() => expect(field.getAttribute('aria-invalid')).toBe('true'));
    expect(dialog.getByText('Too large')).toBeTruthy();
    expect(dialog.getByLabelText(text.amount('Loan')).getAttribute('aria-invalid')).toBe('false');
  });
});
