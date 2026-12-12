import type { AuthToken, LoginRequest } from '../types/auth';
import { request } from './client';

export function postLogin(body: LoginRequest) {
  return request<AuthToken>('/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
}

export function postLogout() {
  return request<undefined>('/auth/logout', { method: 'POST' }, { keepSessionOnOutage: true });
}
