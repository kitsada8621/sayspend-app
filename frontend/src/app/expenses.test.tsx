import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { apiUrl, failure, loggedIn, success, shell } from '../test/api';
import { setViewport } from '../test/viewport';
import type { Expense } from '../types/expense';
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
    checklist: 'Fixed cost ของเดือนนี้',
    december: 'ธันวาคม 2569',
    november: 'พฤศจิกายน 2569',
    march: 'มี.ค.',
    marchYear: 'มีนาคม 2568',
    previousMonth: 'เดือนก่อนหน้า',
    nextMonth: 'เดือนถัดไป',
    previousYear: 'ปีก่อนหน้า',
    add: 'เพิ่มรายจ่าย',
    total: '฿1,300.50',
    amount: '฿1,234.50',
    day: '5 ธ.ค. 2569',
    otherDay: '1 ธ.ค. 2569',
    noCategory: 'ไม่มีหมวด',
    noMethod: 'ไม่ระบุ',
    paid: 'จ่ายแล้ว',
    unpaid: 'ยังไม่จ่าย',
    all: 'ทั้งหมด',
    empty: 'ไม่มีรายจ่าย',
    totals: { month: 'ยอดรวมทั้งเดือน', filtered: 'ยอดรวมตามตัวกรอง', count: '3 รายการ' },
    last7: '7 วันล่าสุด',
    clearRange: 'ล้างช่วงวันที่',
    clearCategory: 'ล้างหมวดหมู่',
    filters: { range: 'ช่วงวันที่', from: 'ตั้งแต่วันที่', to: 'ถึงวันที่', category: 'หมวดหมู่', method: 'วิธีชำระเงิน', status: 'สถานะ', clear: 'ล้างตัวกรอง' },
    fields: { name: 'ชื่อรายการ', amount: 'จำนวนเงิน', date: 'วันที่', note: 'โน้ต' },
    save: 'บันทึก',
    cancel: 'ยกเลิก',
    edit: (name: string) => `แก้ไข ${name}`,
    remove: (name: string) => `ลบ ${name}`,
    confirmRemove: 'ลบ',
    required: 'กรุณากรอกข้อมูลช่องนี้',
    badAmount: 'กรุณากรอกจำนวนเงินที่มากกว่า 0 และมีทศนิยมไม่เกิน 2 ตำแหน่ง',
  },
  en: {
    nav: 'Expenses',
    checklist: 'Fixed cost this month',
    december: 'December 2026',
    november: 'November 2026',
    march: 'Mar',
    marchYear: 'March 2025',
    previousMonth: 'Previous month',
    nextMonth: 'Next month',
    previousYear: 'Previous year',
    add: 'Add Expense',
    total: 'THB 1,300.50',
    amount: 'THB 1,234.50',
    day: 'Dec 5, 2026',
    otherDay: 'Dec 1, 2026',
    noCategory: 'No category',
    noMethod: 'Unspecified',
    paid: 'Paid',
    unpaid: 'Unpaid',
    all: 'All',
    empty: 'No Expenses',
    totals: { month: 'Month total', filtered: 'Filtered total', count: '3 items' },
    last7: 'Last 7 days',
    clearRange: 'Clear date range',
    clearCategory: 'Clear Category',
    filters: { range: 'Date range', from: 'From date', to: 'To date', category: 'Category', method: 'Payment Method', status: 'Status', clear: 'Clear filters' },
    fields: { name: 'Name', amount: 'Amount', date: 'Date', note: 'Note' },
    save: 'Save',
    cancel: 'Cancel',
    edit: (name: string) => `Edit ${name}`,
    remove: (name: string) => `Delete ${name}`,
    confirmRemove: 'Delete',
    required: 'This field is required',
    badAmount: 'Enter an amount greater than 0 with at most 2 decimals',
  },
};

const FOOD = { id: 'c1', name: 'Food' };
const CASH = { id: 'p1', name: 'Cash' };

function expense(id: string, name: string, amount: string, date: string, more: Partial<Expense> = {}): Expense {
  return { id, name, amount, date, paid: false, createdAt: '2026-12-01T00:00:00Z', updatedAt: '2026-12-01T00:00:00Z', ...more };
}

const LUNCH = expense('e1', 'Lunch', '1234.50', '2026-12-05', { category: FOOD, paymentMethod: CASH, paid: true, note: 'with Ann' });
const BUS = expense('e2', 'Bus', '16.00', '2026-12-05');
const RENT = expense('e3', 'Rent', '50.00', '2026-12-01');

function paged(data: unknown[], meta: { totalItems?: number; totalAmount?: string } = {}) {
  const totalItems = meta.totalItems ?? data.length;
  return HttpResponse.json({
    status: 200,
    code: 'SUCCESS',
    message: 'OK',
    data,
    meta: { page: 1, pageSize: 20, totalItems, totalPages: Math.ceil(totalItems / 20), totalAmount: meta.totalAmount },
    traceId: 't',
  });
}

describe.each(['th', 'en'] as const)('the Expenses page in %s', (language) => {
  const text = TEXT[language];
  // The query of every list request, and every write.
  let asked: string[];
  let sent: unknown[];
  let expenses: Expense[];

  beforeEach(async () => {
    // Only the date is faked: the month shown and the date a new Expense starts with come from it.
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(new Date(2026, 11, 12, 9, 0));
    asked = [];
    sent = [];
    expenses = [LUNCH, BUS, RENT];
    await i18n.changeLanguage(language);
    server.use(
      loggedIn,
      http.get(apiUrl('/categories'), () => paged([FOOD])),
      http.get(apiUrl('/months/:month/occurrences'), () => HttpResponse.json({ status: 200, code: 'SUCCESS', message: 'OK', data: [], meta: { totalItems: 0 }, traceId: 't' })),
      http.get(apiUrl('/months/:month/summary'), ({ params }) =>
        success({ month: params.month, income: '0.00', fixedCost: '0.00', expense: '0.00', spending: '0.00', leftover: '0.00' }),
      ),
      http.get(apiUrl('/payment-methods'), () => paged([CASH])),
      http.get(apiUrl('/expenses'), ({ request }) => {
        asked.push(new URL(request.url).searchParams.toString());
        return paged(expenses, { totalAmount: expenses.length ? '1300.50' : '0.00' });
      }),
      http.post(apiUrl('/expenses'), async ({ request }) => {
        sent.push({ method: 'POST', body: await request.json() });
        return success(LUNCH);
      }),
      http.put(apiUrl('/expenses/e1'), async ({ request }) => {
        sent.push({ method: 'PUT', body: await request.json() });
        return success(LUNCH);
      }),
      http.delete(apiUrl('/expenses/e1'), () => {
        sent.push({ method: 'DELETE' });
        expenses = [BUS, RENT];
        return success();
      }),
    );
    await router.navigate('/');
  });

  async function openPage() {
    const user = userEvent.setup();
    render(<App />);
    await user.click(await screen.findByRole('link', { name: text.nav }));
    await screen.findByRole('heading', { level: 1, name: text.nav });
    return user;
  }

  const rowOf = (name: string) => screen.getByRole('cell', { name: new RegExp(name) }).closest('tr')!;
  const input = (label: string) => within(screen.getByRole('dialog')).getByLabelText(label, { selector: 'input, textarea' }) as HTMLInputElement;

  async function choose(user: ReturnType<typeof userEvent.setup>, label: string, option: string, scope = document.body) {
    await user.click(within(scope).getByRole('combobox', { name: label }));
    await user.click(screen.getByRole('option', { name: option }));
  }

  // The filter menus of several values stay open until closed.
  async function pick(user: ReturnType<typeof userEvent.setup>, label: string, ...options: string[]) {
    await user.click(screen.getByRole('combobox', { name: label }));
    for (const option of options) await user.click(screen.getByRole('option', { name: option }));
    await user.keyboard('{Escape}');
  }

  it('shows the current Month with its total', async () => {
    await openPage();

    expect(await screen.findByText('Lunch')).toBeTruthy();
    expect(screen.getByRole('button', { name: text.december })).toBeTruthy();
    expect(screen.getByTestId('expense-total').textContent?.replace(/\s/g, ' ')).toContain(text.total);
    const lunch = rowOf('Lunch').textContent!.replace(/\s/g, ' ');
    for (const part of [text.amount, text.day, 'Food', 'Cash', text.paid, 'with Ann']) expect(lunch).toContain(part);
    const bus = rowOf('Bus').textContent!;
    for (const part of [text.noCategory, text.noMethod, text.unpaid]) expect(bus).toContain(part);
    expect(asked).toEqual(['month=2026-12&page=1&pageSize=20']);
  });

  it('moves between Months with the arrows and the picker', async () => {
    const user = await openPage();

    await user.click(screen.getByRole('button', { name: text.previousMonth }));
    expect(screen.getByRole('button', { name: text.november })).toBeTruthy();
    await user.click(screen.getByRole('button', { name: text.nextMonth }));
    await user.click(screen.getByRole('button', { name: text.nextMonth }));
    await waitFor(() => expect(asked.at(-1)).toBe('month=2027-01&page=1&pageSize=20'));

    await user.click(screen.getByRole('button', { name: /2570|2027/ }));
    await user.click(screen.getByRole('button', { name: text.previousYear }));
    await user.click(screen.getByRole('button', { name: text.previousYear }));
    await user.click(screen.getByRole('button', { name: text.march }));

    expect(await screen.findByRole('button', { name: text.marchYear })).toBeTruthy();
    await waitFor(() => expect(asked.at(-1)).toBe('month=2025-03&page=1&pageSize=20'));
  });

  it('filters the list and can clear the filters', async () => {
    const user = await openPage();
    await screen.findByText('Lunch');

    await pick(user, text.filters.category, text.noCategory);
    await pick(user, text.filters.method, 'Cash');
    await choose(user, text.filters.status, text.unpaid);
    await waitFor(() =>
      expect(asked.at(-1)).toBe('month=2026-12&categoryId=none&paymentMethodId=p1&paid=false&page=1&pageSize=20'),
    );

    // A date range takes the place of the Month.
    await user.click(screen.getByRole('textbox', { name: text.filters.range }));
    fireEvent.change(screen.getByLabelText(text.filters.from), { target: { value: '2026-11-15' } });
    fireEvent.change(screen.getByLabelText(text.filters.to), { target: { value: '2026-12-15' } });
    await waitFor(() =>
      expect(asked.at(-1)).toBe(
        'from=2026-11-15&to=2026-12-15&categoryId=none&paymentMethodId=p1&paid=false&page=1&pageSize=20',
      ),
    );
    expect(screen.queryByRole('button', { name: text.december })).toBeNull();
    await user.keyboard('{Escape}');

    await user.click(screen.getByRole('button', { name: text.filters.clear }));
    expect(await screen.findByRole('button', { name: text.december })).toBeTruthy();
    expect(screen.getByRole('combobox', { name: text.filters.category }).textContent).toBe(text.all);
  });

  it('filters by several Categories and Payment Methods, shown as chips', async () => {
    const user = await openPage();
    await screen.findByText('Lunch');

    await pick(user, text.filters.category, text.noCategory, 'Food');
    await pick(user, text.filters.method, 'Cash', text.noMethod);
    await waitFor(() =>
      expect(asked.at(-1)).toBe(
        'month=2026-12&categoryId=none&categoryId=c1&paymentMethodId=p1&paymentMethodId=none&page=1&pageSize=20',
      ),
    );
    const category = screen.getByRole('combobox', { name: text.filters.category });
    expect(category.textContent).toContain(text.noCategory);
    expect(category.textContent).toContain('Food');

    // The status stays a single choice.
    await choose(user, text.filters.status, text.unpaid);
    await user.click(screen.getByRole('combobox', { name: text.filters.status }));
    expect(screen.getByRole('listbox').getAttribute('aria-multiselectable')).toBeNull();
    await user.keyboard('{Escape}');

    // One button clears all the chosen values of a filter.
    await user.click(screen.getByRole('button', { name: text.clearCategory }));
    await waitFor(() =>
      expect(asked.at(-1)).toBe('month=2026-12&paymentMethodId=p1&paymentMethodId=none&paid=false&page=1&pageSize=20'),
    );
    expect(screen.getByRole('combobox', { name: text.filters.category }).textContent).toBe(text.all);
  });

  it('labels the total by what it sums up', async () => {
    const user = await openPage();
    await screen.findByText('Lunch');
    const total = () => screen.getByTestId('expense-total').textContent!.replace(/\s/g, ' ');

    expect(total()).toContain(text.totals.month);
    expect(total()).toContain(text.totals.count);
    await pick(user, text.filters.category, text.noCategory);
    await waitFor(() => expect(total()).toContain(text.totals.filtered));
  });

  it('picks a recent range at once and clears a filter on its own', async () => {
    const user = await openPage();
    await screen.findByText('Lunch');

    await user.click(screen.getByRole('textbox', { name: text.filters.range }));
    await user.click(screen.getByRole('button', { name: text.last7 }));
    await waitFor(() => expect(asked.at(-1)).toBe('from=2026-12-06&to=2026-12-12&page=1&pageSize=20'));
    await user.keyboard('{Escape}');

    await pick(user, text.filters.category, text.noCategory);
    await waitFor(() => expect(asked.at(-1)).toContain('categoryId=none'));
    await user.click(screen.getByRole('button', { name: text.clearCategory }));
    await waitFor(() => expect(asked.at(-1)).toBe('from=2026-12-06&to=2026-12-12&page=1&pageSize=20'));

    await user.click(screen.getByRole('button', { name: text.clearRange }));
    expect(await screen.findByRole('button', { name: text.december })).toBeTruthy();
    await waitFor(() => expect(asked.at(-1)).toBe('month=2026-12&page=1&pageSize=20'));
  });

  it('shows what the server refuses in a range', async () => {
    const user = await openPage();
    server.use(
      http.get(apiUrl('/expenses'), () =>
        failure(400, 'VALIDATION_ERROR', 'server says invalid', [{ field: 'to', message: 'server says too early' }]),
      ),
    );

    await user.click(screen.getByRole('textbox', { name: text.filters.range }));
    fireEvent.change(screen.getByLabelText(text.filters.from), { target: { value: '2026-12-15' } });

    // Both on the range field and on the date it is about.
    expect(await screen.findAllByText('server says too early')).toHaveLength(2);
    await user.keyboard('{Escape}');
    expect(screen.getByRole('alert').textContent).toContain('server says invalid');
  });

  it('adds an Expense dated today and unpaid', async () => {
    const user = await openPage();

    await user.click(screen.getByRole('button', { name: text.add }));
    expect(input(text.fields.date).value).toBe('2026-12-12');
    await user.click(screen.getByRole('button', { name: text.save }));
    expect(screen.getAllByText(text.required)).toHaveLength(2);
    await user.type(input(text.fields.amount), '1.005');
    expect(screen.getByText(text.badAmount)).toBeTruthy();
    expect(sent).toEqual([]);

    await user.type(input(text.fields.name), '  Coffee ');
    await user.clear(input(text.fields.amount));
    await user.type(input(text.fields.amount), '65.5');
    await user.click(screen.getByRole('button', { name: text.save }));

    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(sent).toEqual([
      {
        method: 'POST',
        body: { name: 'Coffee', amount: '65.5', date: '2026-12-12', categoryId: null, paymentMethodId: null, paid: false, note: null },
      },
    ]);
  });

  it('edits an Expense, starting from what it says', async () => {
    const user = await openPage();

    await user.click(await screen.findByRole('button', { name: text.edit('Lunch') }));
    expect(input(text.fields.name).value).toBe('Lunch');
    expect(input(text.fields.amount).value).toBe('1234.50');
    expect(input(text.fields.date).value).toBe('2026-12-05');
    expect(input(text.fields.note).value).toBe('with Ann');
    await choose(user, text.filters.category, text.noCategory, screen.getByRole('dialog'));
    await user.click(within(screen.getByRole('dialog')).getByRole('checkbox', { name: text.paid }));
    await user.click(screen.getByRole('button', { name: text.save }));

    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(sent).toEqual([
      {
        method: 'PUT',
        body: { name: 'Lunch', amount: '1234.50', date: '2026-12-05', categoryId: null, paymentMethodId: 'p1', paid: false, note: 'with Ann' },
      },
    ]);
  });

  it('shows what the server refuses in the form', async () => {
    const user = await openPage();
    await user.click(await screen.findByRole('button', { name: text.edit('Lunch') }));

    server.use(
      http.put(apiUrl('/expenses/e1'), () => failure(422, 'BUSINESS_RULE_VIOLATION', 'server says gone'), { once: true }),
    );
    await user.click(screen.getByRole('button', { name: text.save }));
    expect((await screen.findByRole('alert')).textContent).toContain('server says gone');

    server.use(
      http.put(apiUrl('/expenses/e1'), () =>
        failure(400, 'VALIDATION_ERROR', 'server says invalid', [{ field: 'date', message: 'server says bad date' }]),
      ),
    );
    await user.click(screen.getByRole('button', { name: text.save }));
    expect(await screen.findByText('server says bad date')).toBeTruthy();
  });

  it('deletes only after a confirmation', async () => {
    const user = await openPage();

    await user.click(await screen.findByRole('button', { name: text.remove('Lunch') }));
    expect(screen.getByRole('dialog').textContent).toContain('Lunch');
    await user.click(screen.getByRole('button', { name: text.cancel }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(sent).toEqual([]);

    await user.click(screen.getByRole('button', { name: text.remove('Lunch') }));
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: text.confirmRemove }));

    await waitFor(() => expect(screen.queryByText('Lunch')).toBeNull());
    expect(sent).toEqual([{ method: 'DELETE' }]);
  });

  it('says when there is nothing, and turns the pages', async () => {
    expenses = [];
    const user = await openPage();
    expect(await screen.findByText(text.empty)).toBeTruthy();

    server.use(
      http.get(apiUrl('/expenses'), ({ request }) => {
        asked.push(new URL(request.url).searchParams.toString());
        return paged([RENT], { totalItems: 21, totalAmount: '1300.50' });
      }),
    );
    await user.click(screen.getByRole('button', { name: text.previousMonth }));
    await user.click(await screen.findByRole('button', { name: /หน้าถัดไป|Next page/ }));
    await waitFor(() => expect(asked.at(-1)).toBe('month=2026-11&page=2&pageSize=20'));
  });

  it('groups the Expenses by day and uses a bottom sheet on a phone', async () => {
    setViewport({ width: 390, dark: false });
    const user = userEvent.setup();
    render(<App />);
    await user.click(await screen.findByRole('button', { name: /เปิดเมนู|Open menu/ }));
    await user.click(screen.getByRole('link', { name: text.nav }));

    await screen.findByText('Lunch');
    expect(screen.queryByRole('table')).toBeNull();
    // The roles are readable once the menu has finished closing.
    const days = (await screen.findAllByRole('heading', { level: 2 })).map((heading) => heading.textContent);
    // The checklist of the Month comes before the days.
    expect(days).toEqual([text.checklist, text.day, text.otherDay]);
    const first = screen.getByRole('region', { name: text.day });
    // A card lists its data as label and value rows, with the status in a pill.
    const [lunch] = within(first).getAllByRole('article');
    expect(within(lunch).getAllByRole('term').map((term) => term.textContent)).toEqual([
      text.filters.category,
      text.filters.method,
    ]);
    expect(within(lunch).getAllByRole('definition').map((value) => value.textContent)).toEqual(['Food', 'Cash']);
    expect(within(lunch).getByTestId('status-pill').textContent).toBe(text.paid);
    expect(within(first).getByText('Lunch')).toBeTruthy();
    expect(within(first).getByText('Bus')).toBeTruthy();
    expect(within(first).queryByText('Rent')).toBeNull();

    await user.click(screen.getByRole('button', { name: text.add }));
    expect(screen.getByRole('dialog').className).toContain('MuiDrawer-paper');
  });
});
