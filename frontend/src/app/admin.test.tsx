import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { apiUrl, failure, loggedIn, success, USER } from '../test/api';
import type { User } from '../types/auth';
import { App } from './App';
import './i18n';
import { router } from './router';

const server = setupServer();
beforeAll(() => server.listen({ onUnhandledFrame: 'error' }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

const ADMIN: User = { id: 'u1', email: USER.email, role: 'admin', status: 'active', createdAt: '2026-01-01T00:00:00Z' };
const MEMBER: User = { ...ADMIN, id: 'u2', email: 'malee@example.com', role: 'user' };

const adminLoggedIn = http.post(apiUrl('/auth/refresh'), () =>
  success({ accessToken: 'access-1', expiresIn: 900, user: ADMIN }),
);

function page(users: User[], meta: { page?: number; totalItems?: number } = {}) {
  const totalItems = meta.totalItems ?? users.length;
  return HttpResponse.json({
    status: 200,
    code: 'SUCCESS',
    message: 'OK',
    data: users,
    meta: { page: meta.page ?? 1, pageSize: 20, totalItems, totalPages: Math.ceil(totalItems / 20) },
    traceId: 't',
  });
}

const TEXT = {
  th: {
    nav: 'ผู้ใช้',
    member: 'ผู้ใช้',
    admin: 'ผู้ดูแล',
    create: 'เพิ่มผู้ใช้',
    email: 'อีเมล',
    save: 'บันทึก',
    close: 'ปิด',
    cancel: 'ยกเลิก',
    temporary: 'รหัสผ่านชั่วคราว',
    deactivate: 'ปิดใช้งาน',
    reactivate: 'เปิดใช้งาน',
    remove: 'ลบ',
    confirmRemove: 'ลบถาวร',
    deactivated: 'ปิดใช้งานแล้ว',
    required: 'กรุณากรอกข้อมูลช่องนี้',
    invalid: 'กรุณากรอกอีเมลให้ถูกต้อง',
    next: 'หน้าถัดไป',
  },
  en: {
    nav: 'Users',
    member: 'User',
    admin: 'Admin',
    create: 'Add user',
    email: 'Email',
    save: 'Save',
    close: 'Close',
    cancel: 'Cancel',
    temporary: 'Temporary password',
    deactivate: 'Deactivate',
    reactivate: 'Reactivate',
    remove: 'Delete',
    confirmRemove: 'Delete permanently',
    deactivated: 'Deactivated',
    required: 'This field is required',
    invalid: 'Enter a valid email address',
    next: 'Next page',
  },
};

describe.each(['th', 'en'] as const)('managing users in %s', (language) => {
  const text = TEXT[language];
  const row = (email: string) => within(screen.getByRole('row', { name: new RegExp(email) }));
  let users: User[];

  async function openPage() {
    const user = userEvent.setup();
    render(<App />);
    await user.click(await screen.findByRole('link', { name: text.nav }));
    await screen.findByText(MEMBER.email);
    return user;
  }

  beforeEach(async () => {
    await i18n.changeLanguage(language);
    users = [ADMIN, MEMBER];
    server.use(
      adminLoggedIn,
      http.get(apiUrl('/admin/users'), () => page(users)),
    );
    await router.navigate('/');
  });

  it('lists every user with role and status', async () => {
    await openPage();

    expect(screen.getByRole('heading', { level: 1, name: text.nav })).toBeTruthy();
    expect(row(MEMBER.email).getByText(text.member)).toBeTruthy();
    expect(row(ADMIN.email).getByText(text.admin)).toBeTruthy();
  });

  it('offers no action against the admin who is looking', async () => {
    await openPage();

    expect(row(ADMIN.email).queryByRole('button')).toBeNull();
  });

  it('keeps the page from a User', async () => {
    server.use(loggedIn);
    render(<App />);
    await screen.findByRole('navigation');

    await router.navigate('/admin/users');

    await waitFor(() => expect(router.state.location.pathname).toBe('/'));
    expect(screen.queryByRole('link', { name: text.nav })).toBeNull();
  });

  it('creates a user and shows the temporary password once', async () => {
    let sent: unknown;
    server.use(
      http.post(apiUrl('/admin/users'), async ({ request }) => {
        sent = await request.json();
        const created = { ...MEMBER, id: 'u3', email: 'new@example.com' };
        users = [...users, created];
        return HttpResponse.json(
          { status: 201, code: 'CREATED', message: 'Created', data: { user: created, temporaryPassword: 'TEMP-1234' }, traceId: 't' },
          { status: 201 },
        );
      }),
    );
    const user = await openPage();

    await user.click(screen.getByRole('button', { name: text.create }));
    await user.type(screen.getByLabelText(text.email, { selector: 'input' }), 'new@example.com');
    await user.click(screen.getByRole('button', { name: text.save }));

    const password = await screen.findByLabelText(text.temporary, { selector: 'input' });
    expect((password as HTMLInputElement).value).toBe('TEMP-1234');
    expect(sent).toEqual({ email: 'new@example.com' });

    await user.click(screen.getByRole('button', { name: text.close }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(await screen.findByText('new@example.com')).toBeTruthy();
    await user.click(screen.getByRole('button', { name: text.create }));
    expect(screen.queryByDisplayValue('TEMP-1234')).toBeNull();
  });

  it('checks the email before asking, and shows what the server refuses', async () => {
    server.use(http.post(apiUrl('/admin/users'), () => failure(409, 'CONFLICT', 'server says taken')));
    const user = await openPage();
    await user.click(screen.getByRole('button', { name: text.create }));

    await user.click(screen.getByRole('button', { name: text.save }));
    expect(screen.getByText(text.required)).toBeTruthy();
    await user.type(screen.getByLabelText(text.email, { selector: 'input' }), 'nope');
    await user.click(screen.getByRole('button', { name: text.save }));
    expect(screen.getByText(text.invalid)).toBeTruthy();

    await user.type(screen.getByLabelText(text.email, { selector: 'input' }), '@example.com');
    await user.click(screen.getByRole('button', { name: text.save }));
    expect((await screen.findByRole('alert')).textContent).toContain('server says taken');
  });

  it('deactivates and reactivates a user', async () => {
    const sent: unknown[] = [];
    server.use(
      http.put(apiUrl('/admin/users/u2/status'), async ({ request }) => {
        const body = (await request.json()) as { status: User['status'] };
        sent.push(body);
        users = [ADMIN, { ...MEMBER, status: body.status }];
        return success(users[1]);
      }),
    );
    const user = await openPage();

    await user.click(row(MEMBER.email).getByRole('button', { name: text.deactivate }));
    expect(await screen.findByText(text.deactivated)).toBeTruthy();
    await user.click(row(MEMBER.email).getByRole('button', { name: text.reactivate }));
    await waitFor(() => expect(screen.queryByText(text.deactivated)).toBeNull());

    expect(sent).toEqual([{ status: 'deactivated' }, { status: 'active' }]);
  });

  it('deletes only after a confirmation', async () => {
    let deleted = 0;
    server.use(
      http.delete(apiUrl('/admin/users/u2'), () => {
        deleted += 1;
        users = [ADMIN];
        return success();
      }),
    );
    const user = await openPage();

    await user.click(row(MEMBER.email).getByRole('button', { name: text.remove }));
    expect(screen.getByRole('dialog').textContent).toContain(MEMBER.email);
    await user.click(screen.getByRole('button', { name: text.cancel }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(deleted).toBe(0);

    await user.click(row(MEMBER.email).getByRole('button', { name: text.remove }));
    await user.click(screen.getByRole('button', { name: text.confirmRemove }));
    await waitFor(() => expect(screen.queryByText(MEMBER.email)).toBeNull());
    expect(deleted).toBe(1);
  });

  it('shows the server message when a change is refused', async () => {
    server.use(http.delete(apiUrl('/admin/users/u2'), () => failure(422, 'BUSINESS_RULE_VIOLATION', 'server says no')));
    const user = await openPage();

    await user.click(row(MEMBER.email).getByRole('button', { name: text.remove }));
    await user.click(screen.getByRole('button', { name: text.confirmRemove }));

    expect((await screen.findByRole('alert')).textContent).toContain('server says no');
  });

  it('turns the pages', async () => {
    const asked: string[] = [];
    server.use(
      http.get(apiUrl('/admin/users'), ({ request }) => {
        const query = new URL(request.url).searchParams;
        asked.push(query.toString());
        const number = Number(query.get('page'));
        return page(number === 1 ? [ADMIN, MEMBER] : [{ ...MEMBER, id: 'u9', email: 'last@example.com' }], {
          page: number,
          totalItems: 21,
        });
      }),
    );
    const user = await openPage();

    await user.click(screen.getByRole('button', { name: text.next }));

    expect(await screen.findByText('last@example.com')).toBeTruthy();
    expect(asked).toEqual(['page=1&pageSize=20', 'page=2&pageSize=20']);
  });
});
