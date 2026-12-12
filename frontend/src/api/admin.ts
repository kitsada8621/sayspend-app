import type { User } from '../types/auth';
import type { IssuedLink, PasswordReset, PasswordResetMethod } from '../types/link';
import type { CreatedUser, SettableStatus } from '../types/user';
import { request } from './client';

const jsonBody = (method: string, body: unknown) => ({
  method,
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify(body),
});

export function getUsers(page: number, pageSize: number) {
  return request<User[]>(`/admin/users?page=${page}&pageSize=${pageSize}`);
}

export function postUser(email: string) {
  return request<CreatedUser>('/admin/users', jsonBody('POST', { email }));
}

export function putUserStatus(id: string, status: SettableStatus) {
  return request<User>(`/admin/users/${id}/status`, jsonBody('PUT', { status }));
}

export function deleteUser(id: string) {
  return request<undefined>(`/admin/users/${id}`, { method: 'DELETE' });
}

export function postInvitation(email: string) {
  return request<IssuedLink>('/admin/invitations', jsonBody('POST', { email }));
}

export function postPasswordReset(id: string, method: PasswordResetMethod) {
  return request<PasswordReset>(`/admin/users/${id}/password-reset`, jsonBody('POST', { method }));
}
