import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { apiUrl, failure, loggedIn, success, shell } from '../test/api';
import type { Recurring as Income } from '../types/recurring';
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
    manage: 'จัดการ',
    expenses: 'รายรับรายจ่าย',
    tab: 'รายรับประจำ',
    add: 'เพิ่มรายรับ',
    empty: 'ยังไม่มีรายรับ',
    amount: '฿30,000.00',
    name: 'ชื่อรายการ',
    money: 'จำนวนเงิน',
    save: 'บันทึก',
    cancel: 'ยกเลิก',
    active: (name: string) => `ใช้งาน ${name}`,
    edit: (name: string) => `แก้ไข ${name}`,
    remove: (name: string) => `ลบ ${name}`,
    confirmRemove: 'ลบ',
    required: 'กรุณากรอกข้อมูลช่องนี้',
    badAmount: 'กรุณากรอกจำนวนเงินที่มากกว่า 0 และมีทศนิยมไม่เกิน 2 ตำแหน่ง',
    summary: ['รายรับ฿30,000.00', 'รายจ่าย฿31,200.50', 'ยอดเหลือใช้-฿1,200.50', 'Fixed cost ที่ยังไม่บันทึก฿450.00'],
    after: 'ยอดเหลือใช้฿0.00',
    previousMonth: 'เดือนก่อนหน้า',
    range: 'ช่วงวันที่',
    from: 'ตั้งแต่วันที่',
    deleteExpense: 'ลบ Rent',
  },
  en: {
    manage: 'Manage',
    expenses: 'Expenses',
    tab: 'Income',
    add: 'Add Income',
    empty: 'No Income yet',
    amount: 'THB 30,000.00',
    name: 'Name',
    money: 'Amount',
    save: 'Save',
    cancel: 'Cancel',
    active: (name: string) => `Active: ${name}`,
    edit: (name: string) => `Edit ${name}`,
    remove: (name: string) => `Delete ${name}`,
    confirmRemove: 'Delete',
    required: 'This field is required',
    badAmount: 'Enter an amount greater than 0 with at most 2 decimals',
    summary: ['IncomeTHB 30,000.00', 'ExpensesTHB 31,200.50', 'Leftover-THB 1,200.50', 'Fixed cost still to recordTHB 450.00'],
    after: 'LeftoverTHB 0.00',
    previousMonth: 'Previous month',
    range: 'Date range',
    from: 'From date',
    deleteExpense: 'Delete Rent',
  },
};

function paged(data: unknown[], totalItems = data.length) {
  return HttpResponse.json({
    status: 200,
    code: 'SUCCESS',
    message: 'OK',
    data,
    meta: { page: 1, pageSize: 20, totalItems, totalPages: Math.ceil(totalItems / 20), totalAmount: '0.00' },
    traceId: 't',
  });
}

const SALARY: Income = { id: 'i1', name: 'Salary', amount: '30000.00', active: true };

describe.each(['th', 'en'] as const)('Income in %s', (language) => {
  const text = TEXT[language];
  let incomes: Income[];
  let sent: unknown[];

  beforeEach(async () => {
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(new Date(2026, 11, 12, 9, 0));
    incomes = [SALARY];
    sent = [];
    await i18n.changeLanguage(language);
    server.use(
      loggedIn,
      http.get(apiUrl('/categories'), () => paged([])),
      http.get(apiUrl('/payment-methods'), () => paged([])),
      http.get(apiUrl('/incomes'), () => paged(incomes)),
      http.post(apiUrl('/incomes'), async ({ request }) => {
        const body = (await request.json()) as { name: string; amount: string };
        sent.push({ method: 'POST', body });
        incomes = [...incomes, { id: 'i2', active: true, ...body }];
        return success(incomes.at(-1));
      }),
      http.patch(apiUrl('/incomes/i1'), async ({ request }) => {
        const body = (await request.json()) as { name: string; amount: string };
        sent.push({ method: 'PATCH', body });
        incomes = [{ ...SALARY, ...body }];
        return success(incomes[0]);
      }),
      http.put(apiUrl('/incomes/i1/active'), async ({ request }) => {
        const body = (await request.json()) as { active: boolean };
        sent.push({ method: 'PUT', body });
        incomes = [{ ...SALARY, ...body }];
        return success(incomes[0]);
      }),
      http.delete(apiUrl('/incomes/i1'), () => {
        sent.push({ method: 'DELETE' });
        incomes = [];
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

  it('lists them with the amount of the current Month', async () => {
    await openTab();

    const row = (await screen.findByText('Salary')).closest('li')!;
    expect(row.textContent!.replace(/\s/g, ' ')).toContain(text.amount);
    expect(screen.getByRole<HTMLInputElement>('switch', { name: text.active('Salary') }).checked).toBe(true);
  });

  it('adds one, checking the fields first', async () => {
    incomes = [];
    const user = await openTab();
    expect(await screen.findByText(text.empty)).toBeTruthy();

    await user.click(screen.getByRole('button', { name: text.add }));
    await user.click(screen.getByRole('button', { name: text.save }));
    expect(screen.getAllByText(text.required)).toHaveLength(2);
    await user.type(input(text.money), '0');
    await user.click(screen.getByRole('button', { name: text.save }));
    expect(screen.getByText(text.badAmount)).toBeTruthy();
    expect(sent).toEqual([]);

    await user.type(input(text.name), ' Bonus ');
    await user.clear(input(text.money));
    await user.type(input(text.money), '500');
    await user.click(screen.getByRole('button', { name: text.save }));

    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(await screen.findByText('Bonus')).toBeTruthy();
    expect(sent).toEqual([{ method: 'POST', body: { name: 'Bonus', amount: '500' } }]);
  });

  it('edits one and shows what the server refuses', async () => {
    const user = await openTab();
    await user.click(await screen.findByRole('button', { name: text.edit('Salary') }));
    expect(input(text.money).value).toBe('30000.00');

    server.use(
      http.patch(
        apiUrl('/incomes/i1'),
        () => failure(400, 'VALIDATION_ERROR', 'server says invalid', [{ field: 'amount', message: 'server says too much' }]),
        { once: true },
      ),
    );
    await user.click(screen.getByRole('button', { name: text.save }));
    expect(await screen.findByText('server says too much')).toBeTruthy();

    await user.clear(input(text.money));
    await user.type(input(text.money), '32000');
    await user.click(screen.getByRole('button', { name: text.save }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(sent).toEqual([{ method: 'PATCH', body: { name: 'Salary', amount: '32000' } }]);
  });

  it('turns one off', async () => {
    const user = await openTab();

    await user.click(await screen.findByRole('switch', { name: text.active('Salary') }));

    await waitFor(() => expect(screen.getByRole<HTMLInputElement>('switch', { name: text.active('Salary') }).checked).toBe(false));
    expect(sent).toEqual([{ method: 'PUT', body: { active: false } }]);
  });

  it('deletes only after a confirmation', async () => {
    const user = await openTab();

    await user.click(await screen.findByRole('button', { name: text.remove('Salary') }));
    await user.click(screen.getByRole('button', { name: text.cancel }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(sent).toEqual([]);

    await user.click(screen.getByRole('button', { name: text.remove('Salary') }));
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: text.confirmRemove }));
    expect(await screen.findByText(text.empty)).toBeTruthy();
    expect(sent).toEqual([{ method: 'DELETE' }]);
  });

  it('sums up the Month on the Expense page, and again after a change', async () => {
    const asked: string[] = [];
    let spent = '31200.50';
    let leftover = '-1200.50';
    const rent = { id: 'e1', name: 'Rent', amount: '1200.50', date: '2026-12-01', paid: false, createdAt: '', updatedAt: '' };
    server.use(
      http.get(apiUrl('/expenses'), () => paged([rent])),
      http.get(apiUrl('/months/:month/occurrences'), () => HttpResponse.json({ status: 200, code: 'SUCCESS', message: 'OK', data: [], meta: { totalItems: 0 }, traceId: 't' })),
      http.get(apiUrl('/months/:month/summary'), ({ params }) => {
        asked.push(String(params.month));
        return success({ month: params.month, income: '30000.00', expense: spent, spending: spent, leftover, fixedCostUnrecorded: '450.00' });
      }),
      http.delete(apiUrl('/expenses/e1'), () => {
        [spent, leftover] = ['30000.00', '0.00'];
        return success();
      }),
    );
    const user = userEvent.setup();
    render(<App />);
    await user.click(await screen.findByRole('link', { name: text.expenses }));

    const row = () => screen.getByTestId('month-summary').textContent!.replace(/\s/g, ' ');
    await waitFor(() => expect(screen.getByTestId('month-summary')).toBeTruthy());
    for (const part of text.summary) expect(row()).toContain(part);
    // The Fixed Cost still to record is information, not one of the totals Leftover follows.
    expect(screen.getByTestId('month-summary').querySelector('[data-info]')!.textContent!.replace(/\s/g, ' ')).toBe(text.summary[3]);

    await user.click(await screen.findByRole('button', { name: text.deleteExpense }));
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: text.confirmRemove }));
    await waitFor(() => expect(row()).toContain(text.after));

    // Readable again once the dialog has finished closing.
    await user.click(await screen.findByRole('button', { name: text.previousMonth }));
    await waitFor(() => expect(asked.at(-1)).toBe('2026-11'));

    // A date range is not a Month, so there is nothing to sum up.
    await user.click(screen.getByRole('textbox', { name: text.range }));
    await user.type(screen.getByLabelText(text.from), '2026-11-01');
    await waitFor(() => expect(screen.queryByTestId('month-summary')).toBeNull());
  });
});
