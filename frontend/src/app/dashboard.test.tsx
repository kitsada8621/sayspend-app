import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { apiUrl, failure, loggedIn, success, shell } from '../test/api';
import { setViewport } from '../test/viewport';
import type { Dashboard } from '../types/dashboard';
import { App } from './App';
import './i18n';
import { router } from './router';

// jsdom cannot draw, so what each chart was last told to show is kept instead.
const drawn = vi.hoisted(() => new Map<Element, unknown>());
vi.mock('echarts/core', () => ({
  use: () => {},
  init: (element: Element) => ({
    setOption: (option: unknown) => drawn.set(element, option),
    resize: () => {},
    dispose: () => drawn.delete(element),
  }),
}));

interface Drawn {
  tooltip: { backgroundColor?: string; textStyle?: { color?: string }; axisPointer?: { lineStyle: { color: string } } };
  series: { type: string; data: unknown[] }[];
  xAxis?: { data: string[] };
  legend?: { selectedMode?: boolean };
}

const server = setupServer(...shell);
beforeAll(() => server.listen({ onUnhandledFrame: 'error' }));
afterEach(() => {
  server.resetHandlers();
  vi.useRealTimers();
});
afterAll(() => server.close());

const TEXT = {
  th: {
    title: 'แดชบอร์ด',
    cards: ['รายรับ', 'รายจ่าย', 'ยอดเหลือใช้'],
    pie: 'สัดส่วนรายจ่าย',
    bars: 'รายรับเทียบรายจ่าย 6 เดือน',
    none: 'ไม่มีหมวด',
    empty: 'ไม่มีรายจ่ายในเดือนนี้',
    december: 'ธันวาคม 2569',
    previous: 'เดือนก่อนหน้า',
    income: '฿30,000.00',
    spending: '฿4,000.00',
    leftover: '฿26,000.00',
    food: '฿3,000.00',
    firstBar: 'ก.ค. 69',
  },
  en: {
    title: 'Dashboard',
    cards: ['Income', 'Spending', 'Leftover'],
    pie: 'Spending breakdown',
    bars: 'Income and spending over 6 months',
    none: 'No category',
    empty: 'Nothing spent this month',
    december: 'December 2026',
    previous: 'Previous month',
    income: 'THB 30,000.00',
    spending: 'THB 4,000.00',
    leftover: 'THB 26,000.00',
    food: 'THB 3,000.00',
    firstBar: 'Jul 26',
  },
};

const DECEMBER: Dashboard = {
  summary: { month: '2026-12', income: '30000.00', expense: '4000.00', spending: '4000.00', leftover: '26000.00', fixedCostUnrecorded: '8000.00' },
  pie: [
    { kind: 'category', category: { id: 'c1', name: 'Food' }, amount: '3000.00', percent: 75 },
    { kind: 'uncategorized', amount: '1000.00', percent: 25 },
  ],
  bars: ['07', '08', '09', '10', '11', '12'].map((month) => ({ month: `2026-${month}`, income: '30000.00', spending: '4000.00' })),
};

const NOVEMBER: Dashboard = {
  summary: { month: '2026-11', income: '0.00', expense: '0.00', spending: '0.00', leftover: '0.00', fixedCostUnrecorded: '0.00' },
  pie: [],
  bars: DECEMBER.bars,
};

const plain = (element: HTMLElement) => element.textContent!.replace(/\s/g, ' ');

function chart(name: string) {
  return drawn.get(screen.getByRole('img', { name })) as Drawn | undefined;
}

describe.each(['th', 'en'] as const)('the Dashboard in %s', (language) => {
  const text = TEXT[language];
  let asked: (string | null)[];

  beforeEach(async () => {
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(new Date(2026, 11, 12, 9, 0));
    asked = [];
    await i18n.changeLanguage(language);
    server.use(
      loggedIn,
      http.get(apiUrl('/dashboard'), ({ request }) => {
        const month = new URL(request.url).searchParams.get('month');
        asked.push(month);
        return success(month === '2026-12' ? DECEMBER : NOVEMBER);
      }),
    );
  });

  async function open() {
    await router.navigate('/dashboard');
    render(<App />);
    await screen.findByRole('heading', { level: 1, name: text.title });
  }

  it('shows the cards of the current Month', async () => {
    await open();

    const cards = await screen.findByTestId('dashboard-cards');
    const amounts = [text.income, text.spending, text.leftover];
    text.cards.forEach((card, index) => expect(plain(cards)).toContain(`${card}${amounts[index]}`));
    expect(asked).toEqual(['2026-12']);
    expect(plain(document.body)).toContain(text.december);
  });

  it('draws the pie with a legend of amounts and percents', async () => {
    await open();

    const legend = within(await screen.findByRole('list', { name: text.pie }));
    const [food, none] = legend.getAllByRole('listitem').map(plain);
    expect(food).toContain('Food');
    expect(food).toContain(text.food);
    expect(food).toContain('75%');
    expect(none).toContain(text.none);
    expect(none).toContain('25%');
    expect(legend.getAllByRole('listitem')).toHaveLength(2);
    await waitFor(() => expect(chart(text.pie)?.series[0].data).toHaveLength(2));
    expect(chart(text.pie)!.series[0].type).toBe('pie');
  });

  it('draws Income against spending for six Months', async () => {
    await open();

    await screen.findByTestId('dashboard-cards');
    await waitFor(() => expect(chart(text.bars)).toBeTruthy());
    const bars = chart(text.bars)!;
    expect(bars.series.map((series) => series.type)).toEqual(['bar', 'bar']);
    expect(bars.series.map((series) => series.data.length)).toEqual([6, 6]);
    expect(bars.xAxis!.data[0]).toBe(text.firstBar);
    // The legend only names the bars: its items are too small to tap on a phone.
    expect(bars.legend!.selectedMode).toBe(false);
  });

  it('shows the Month that is picked', async () => {
    await open();
    await screen.findByTestId('dashboard-cards');

    await userEvent.click(screen.getByRole('button', { name: text.previous }));

    await screen.findByText(text.empty);
    expect(asked).toEqual(['2026-12', '2026-11']);
    expect(screen.queryByRole('img', { name: text.pie })).toBeNull();
  });

  it.each([false, true])('takes the chart colors from the theme (dark: %s)', async (dark) => {
    setViewport({ width: 1280, dark });
    await open();

    await screen.findByTestId('dashboard-cards');
    const primary = dark ? '#A78BFA' : '#8B5CF6';
    await waitFor(() => expect(JSON.stringify(chart(text.bars))).toContain(primary));
    // The pie starts from the accent: there is no Fixed Cost slice in the primary color.
    expect(JSON.stringify(chart(text.pie))).toContain(dark ? '#E8B021' : '#F59E0B');
  });

  it.each([
    [false, '#FFFFFF', '#3D3856', '#655E85'],
    [true, '#1F1C30', '#E4E1EE', '#ABA4C7'],
  ])('draws the tooltips of the charts on the theme surface (dark: %s)', async (dark, surface, ink, muted) => {
    setViewport({ width: 1280, dark });
    await open();

    await screen.findByTestId('dashboard-cards');
    for (const name of [text.pie, text.bars]) {
      await waitFor(() => expect(chart(name)?.tooltip.backgroundColor).toBe(surface));
      expect(chart(name)!.tooltip.textStyle?.color).toBe(ink);
    }
    // The line that follows the pointer across the bars.
    expect(chart(text.bars)!.tooltip.axisPointer?.lineStyle.color).toBe(muted);
  });

  it("shows the server's message when it fails", async () => {
    server.use(http.get(apiUrl('/dashboard'), () => failure(500, 'INTERNAL_ERROR', 'Broken')));
    await open();

    expect((await screen.findByRole('alert')).textContent).toContain('Broken');
  });
});
