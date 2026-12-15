import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { apiUrl, failure, loggedIn, success, shell } from '../test/api';
import type { Label } from '../types/label';
import { App } from './App';
import './i18n';
import { router } from './router';

const server = setupServer(...shell);
beforeAll(() => server.listen({ onUnhandledFrame: 'error' }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

function page(labels: Label[], meta: { page?: number; totalItems?: number } = {}) {
  const totalItems = meta.totalItems ?? labels.length;
  return HttpResponse.json({
    status: 200,
    code: 'SUCCESS',
    message: 'OK',
    data: labels,
    meta: { page: meta.page ?? 1, pageSize: 20, totalItems, totalPages: Math.ceil(totalItems / 20) },
    traceId: 't',
  });
}

const TEXT = {
  th: {
    nav: 'จัดการ',
    tabs: { category: 'หมวดหมู่', paymentMethod: 'วิธีชำระเงิน' },
    add: { category: 'เพิ่มหมวดหมู่', paymentMethod: 'เพิ่มวิธีชำระเงิน' },
    empty: { category: 'ยังไม่มีหมวดหมู่', paymentMethod: 'ยังไม่มีวิธีชำระเงิน' },
    effect: { category: 'ไม่มีหมวด', paymentMethod: 'ไม่ระบุ' },
    name: 'ชื่อ',
    save: 'บันทึก',
    cancel: 'ยกเลิก',
    rename: (name: string) => `แก้ชื่อ ${name}`,
    remove: (name: string) => `ลบ ${name}`,
    confirmRemove: 'ลบ',
    required: 'กรุณากรอกข้อมูลช่องนี้',
    tooLong: 'ข้อความยาวเกินไป',
    next: 'หน้าถัดไป',
  },
  en: {
    nav: 'Manage',
    tabs: { category: 'Categories', paymentMethod: 'Payment Methods' },
    add: { category: 'Add Category', paymentMethod: 'Add Payment Method' },
    empty: { category: 'No Categories yet', paymentMethod: 'No Payment Methods yet' },
    effect: { category: 'uncategorized', paymentMethod: 'unspecified' },
    name: 'Name',
    save: 'Save',
    cancel: 'Cancel',
    rename: (name: string) => `Rename ${name}`,
    remove: (name: string) => `Delete ${name}`,
    confirmRemove: 'Delete',
    required: 'This field is required',
    tooLong: 'This value is too long',
    next: 'Next page',
  },
};

const KINDS = [
  { kind: 'category', path: '/categories' },
  { kind: 'paymentMethod', path: '/payment-methods' },
] as const;

describe.each(['th', 'en'] as const)('the Manage page in %s', (language) => {
  const text = TEXT[language];

  beforeEach(async () => {
    await i18n.changeLanguage(language);
    server.use(
      loggedIn,
      http.get(apiUrl('/categories'), () => page([])),
      http.get(apiUrl('/incomes'), () => page([])),
      http.get(apiUrl('/payment-methods'), () => page([])),
    );
    await router.navigate('/');
  });

  describe.each(KINDS)('on the $kind tab', ({ kind, path }) => {
    const field = () => screen.getByLabelText(text.name, { selector: 'input' });

    async function openTab() {
      const user = userEvent.setup();
      render(<App />);
      await user.click(await screen.findByRole('link', { name: text.nav }));
      await user.click(await screen.findByRole('tab', { name: text.tabs[kind] }));
      return user;
    }

    // Starts the fake API of this list with these items and records what is sent to it.
    function serve(...names: string[]) {
      const state = { labels: names.map((name, i) => ({ id: `l${i}`, name })), sent: [] as unknown[] };
      server.use(
        http.get(apiUrl(path), () => page(state.labels)),
        http.post(apiUrl(path), async ({ request }) => {
          const { name } = (await request.json()) as { name: string };
          state.sent.push({ method: 'POST', name });
          state.labels = [...state.labels, { id: 'new', name }];
          return success(state.labels.at(-1));
        }),
        http.put(apiUrl(`${path}/l0`), async ({ request }) => {
          const { name } = (await request.json()) as { name: string };
          state.sent.push({ method: 'PUT', name });
          state.labels = [{ id: 'l0', name }, ...state.labels.slice(1)];
          return success(state.labels[0]);
        }),
        http.delete(apiUrl(`${path}/l0`), () => {
          state.sent.push({ method: 'DELETE' });
          state.labels = state.labels.slice(1);
          return success();
        }),
      );
      return state;
    }

    it('starts empty and adds the first one', async () => {
      const state = serve();
      const user = await openTab();
      expect(screen.getByRole('heading', { level: 1, name: text.nav })).toBeTruthy();
      expect(await screen.findByText(text.empty[kind])).toBeTruthy();

      await user.click(screen.getByRole('button', { name: text.add[kind] }));
      await user.type(field(), '  Travel ');
      await user.click(screen.getByRole('button', { name: text.save }));

      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
      expect(await screen.findByText('Travel')).toBeTruthy();
      expect(screen.queryByText(text.empty[kind])).toBeNull();
      expect(state.sent).toEqual([{ method: 'POST', name: 'Travel' }]);
    });

    it('checks the name before asking, and shows what the server refuses', async () => {
      const state = serve('Food');
      const user = await openTab();
      await user.click(await screen.findByRole('button', { name: text.add[kind] }));

      await user.click(screen.getByRole('button', { name: text.save }));
      expect(screen.getByText(text.required)).toBeTruthy();
      await user.type(field(), 'a'.repeat(51));
      await user.click(screen.getByRole('button', { name: text.save }));
      expect(screen.getByText(text.tooLong)).toBeTruthy();
      expect(state.sent).toEqual([]);

      server.use(http.post(apiUrl(path), () => failure(409, 'CONFLICT', 'server says taken'), { once: true }));
      await user.clear(field());
      await user.type(field(), 'Food');
      await user.click(screen.getByRole('button', { name: text.save }));
      expect((await screen.findByRole('alert')).textContent).toContain('server says taken');

      server.use(
        http.post(apiUrl(path), () =>
          failure(400, 'VALIDATION_ERROR', 'server says invalid', [{ field: 'name', message: 'server says no name' }]),
        ),
      );
      await user.click(screen.getByRole('button', { name: text.save }));
      expect(await screen.findByText('server says no name')).toBeTruthy();
    });

    it('renames one', async () => {
      const state = serve('Food');
      const user = await openTab();

      await user.click(await screen.findByRole('button', { name: text.rename('Food') }));
      expect((field() as HTMLInputElement).value).toBe('Food');
      await user.clear(field());
      await user.type(field(), 'Meals');
      await user.click(screen.getByRole('button', { name: text.save }));

      expect(await screen.findByText('Meals')).toBeTruthy();
      expect(state.sent).toEqual([{ method: 'PUT', name: 'Meals' }]);
    });

    it('deletes only after a confirmation', async () => {
      const state = serve('Food');
      const user = await openTab();

      await user.click(await screen.findByRole('button', { name: text.remove('Food') }));
      const dialog = screen.getByRole('dialog');
      expect(dialog.textContent).toContain('Food');
      expect(dialog.textContent).toContain(text.effect[kind]);
      await user.click(within(dialog).getByRole('button', { name: text.cancel }));
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
      expect(state.sent).toEqual([]);

      await user.click(screen.getByRole('button', { name: text.remove('Food') }));
      await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: text.confirmRemove }));
      expect(await screen.findByText(text.empty[kind])).toBeTruthy();
      expect(state.sent).toEqual([{ method: 'DELETE' }]);
    });

    it('shows the server message when a delete is refused', async () => {
      serve('Food');
      server.use(http.delete(apiUrl(`${path}/l0`), () => failure(404, 'NOT_FOUND', 'server says gone')));
      const user = await openTab();

      await user.click(await screen.findByRole('button', { name: text.remove('Food') }));
      await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: text.confirmRemove }));

      expect((await screen.findByRole('alert')).textContent).toContain('server says gone');
    });

    it('turns the pages', async () => {
      const asked: string[] = [];
      server.use(
        http.get(apiUrl(path), ({ request }) => {
          const query = new URL(request.url).searchParams;
          asked.push(query.toString());
          const number = Number(query.get('page'));
          return page([{ id: `p${number}`, name: `item ${number}` }], { page: number, totalItems: 21 });
        }),
      );
      const user = await openTab();

      await user.click(await screen.findByRole('button', { name: text.next }));

      expect(await screen.findByText('item 2')).toBeTruthy();
      expect(asked).toEqual(['page=1&pageSize=20', 'page=2&pageSize=20']);
    });
  });
});
