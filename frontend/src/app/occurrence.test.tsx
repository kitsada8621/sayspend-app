import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { apiUrl, failure, loggedIn, success, shell } from '../test/api';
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
    title: 'Fixed cost ของเดือนนี้',
    empty: 'ไม่มี Fixed cost ในเดือนนี้',
    paid: 'จ่ายแล้ว: Loan',
    edit: 'ใส่ยอดจริงของ Electricity',
    remaining: 'เหลือ 9 งวด',
    estimated: 'ประมาณ ฿1,000.00',
    estimate: '฿1,000.00',
    actual: '฿1,234.50',
    field: 'ยอดจริง',
    save: 'บันทึก',
    useEstimate: 'ใช้ยอดประมาณ',
    required: 'กรุณากรอกข้อมูลช่องนี้',
    badAmount: 'กรุณากรอกจำนวนเงินที่มากกว่า 0 และมีทศนิยมไม่เกิน 2 ตำแหน่ง',
    next: 'เดือนถัดไป',
    statusPaid: 'จ่ายแล้ว',
    statusUnpaid: 'ยังไม่จ่าย',
  },
  en: {
    title: 'Fixed cost this month',
    empty: 'No Fixed cost this month',
    paid: 'Paid: Loan',
    edit: 'Set the actual amount of Electricity',
    remaining: 'Installments left: 9',
    estimated: 'Estimated THB 1,000.00',
    estimate: 'THB 1,000.00',
    actual: 'THB 1,234.50',
    field: 'Actual amount',
    save: 'Save',
    useEstimate: 'Use the estimate',
    required: 'This field is required',
    badAmount: 'Enter an amount greater than 0 with at most 2 decimals',
    next: 'Next month',
    statusPaid: 'Paid',
    statusUnpaid: 'Unpaid',
  },
};

const LOAN: Occurrence = {
  fixedCostId: 'f1',
  name: 'Loan',
  month: '2026-12',
  estimatedAmount: '400.00',
  effectiveAmount: '400.00',
  paid: false,
  installmentNumber: 2,
  installmentCount: 10,
  installmentsPaid: 1,
  installmentsRemaining: 9,
};
const ELECTRICITY: Occurrence = {
  fixedCostId: 'f2',
  name: 'Electricity',
  month: '2026-12',
  estimatedAmount: '1000.00',
  effectiveAmount: '1000.00',
  paid: false,
  installmentsPaid: 0,
};

function paged(data: unknown[]) {
  return HttpResponse.json({
    status: 200,
    code: 'SUCCESS',
    message: 'OK',
    data,
    meta: { page: 1, pageSize: 20, totalItems: data.length, totalPages: 1, totalAmount: '0.00' },
    traceId: 't',
  });
}

// Intl separates THB from the number with a no-break space.
const plain = (element: HTMLElement) => element.textContent!.replace(/\s/g, ' ');

describe.each(['th', 'en'] as const)('the Fixed Cost checklist in %s', (language) => {
  const text = TEXT[language];
  let occurrences: Occurrence[];
  let sent: unknown[];
  let summaries: number;

  beforeEach(async () => {
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(new Date(2026, 11, 12, 9, 0));
    occurrences = [LOAN, ELECTRICITY];
    sent = [];
    summaries = 0;
    await i18n.changeLanguage(language);
    server.use(
      loggedIn,
      http.get(apiUrl('/expenses'), () => paged([])),
      http.get(apiUrl('/categories'), () => paged([])),
      http.get(apiUrl('/payment-methods'), () => paged([])),
      http.get(apiUrl('/months/:month/summary'), ({ params }) => {
        summaries++;
        return success({ month: params.month, income: '0.00', fixedCost: '0.00', expense: '0.00', spending: '0.00', leftover: '0.00' });
      }),
      http.get(apiUrl('/months/:month/occurrences'), ({ params }) => paged(params.month === '2026-12' ? occurrences : [])),
      http.patch(apiUrl('/fixed-costs/:id/occurrences/:month'), async ({ params, request }) => {
        const body = (await request.json()) as { paid?: boolean; actualAmount?: string | null };
        sent.push({ path: `${String(params.id)}/${String(params.month)}`, body });
        occurrences = occurrences.map((occurrence) => {
          if (occurrence.fixedCostId !== params.id) return occurrence;
          const changed = { ...occurrence, paid: body.paid ?? occurrence.paid };
          if (body.actualAmount !== undefined) changed.actualAmount = body.actualAmount ?? undefined;
          changed.effectiveAmount = changed.actualAmount ?? changed.estimatedAmount;
          return changed;
        });
        return success(occurrences.find((occurrence) => occurrence.fixedCostId === params.id));
      }),
    );
  });

  async function open() {
    await router.navigate('/expenses');
    render(<App />);
    return within(await screen.findByRole('region', { name: text.title }));
  }

  it('lists the Occurrences of the Month with the installments left', async () => {
    const checklist = await open();

    const [loan, electricity] = await checklist.findAllByRole('listitem');
    expect(plain(loan)).toContain('Loan');
    expect(plain(loan)).toContain(text.remaining);
    expect(plain(electricity)).toContain(text.estimate);
    expect(plain(electricity)).not.toContain(text.estimated);

    await userEvent.click(screen.getByRole('button', { name: text.next }));
    expect(await screen.findByText(text.empty)).toBeTruthy();
  });

  it('shows the Paid Status of each as a status pill', async () => {
    occurrences = [{ ...LOAN, paid: true }, ELECTRICITY];
    const checklist = await open();

    const [loan, electricity] = await checklist.findAllByRole('listitem');
    // The app keeps one query cache, so the list of an earlier test shows until this one arrives.
    await waitFor(() => expect(within(loan).getByTestId('status-pill').textContent).toBe(text.statusPaid));
    expect(within(electricity).getByTestId('status-pill').textContent).toBe(text.statusUnpaid);
  });

  it('ticks and unticks Paid Status, and reads the totals again', async () => {
    const checklist = await open();
    const box = await checklist.findByRole<HTMLInputElement>('checkbox', { name: text.paid });
    const before = summaries;

    await userEvent.click(box);
    await waitFor(() => expect(box.checked).toBe(true));
    await userEvent.click(box);
    await waitFor(() => expect(box.checked).toBe(false));

    expect(sent).toEqual([
      { path: 'f1/2026-12', body: { paid: true } },
      { path: 'f1/2026-12', body: { paid: false } },
    ]);
    expect(summaries).toBeGreaterThan(before);
  });

  it('sets the actual amount, and goes back to the estimate', async () => {
    const checklist = await open();
    await userEvent.click(await checklist.findByRole('button', { name: text.edit }));
    const dialog = within(await screen.findByRole('dialog'));
    const field = dialog.getByRole('textbox', { name: text.field });
    const save = dialog.getByRole('button', { name: text.save });

    await userEvent.click(save);
    expect(dialog.getByText(text.required)).toBeTruthy();
    await userEvent.type(field, '0');
    expect(dialog.getByText(text.badAmount)).toBeTruthy();
    await userEvent.clear(field);
    await userEvent.type(field, ' 1234.5 ');
    await userEvent.click(save);

    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    const electricity = checklist.getAllByRole('listitem')[1];
    await waitFor(() => expect(plain(electricity)).toContain(text.estimated));

    await userEvent.click(checklist.getByRole('button', { name: text.edit }));
    await userEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: text.useEstimate }));
    await waitFor(() => expect(plain(electricity)).not.toContain(text.estimated));
    expect(sent).toEqual([
      { path: 'f2/2026-12', body: { actualAmount: '1234.5' } },
      { path: 'f2/2026-12', body: { actualAmount: null } },
    ]);
  });

  it('shows why a tick was refused', async () => {
    server.use(http.patch(apiUrl('/fixed-costs/:id/occurrences/:month'), () => failure(422, 'BUSINESS_RULE_VIOLATION', 'No such installment')));
    const checklist = await open();

    await userEvent.click(await checklist.findByRole('checkbox', { name: text.paid }));
    expect((await checklist.findByRole('alert')).textContent).toContain('No such installment');
  });
});
