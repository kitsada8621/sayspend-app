import type { ChangePasswordRequest } from '../types/auth';
import { request } from './client';

export function putMyPassword(body: ChangePasswordRequest) {
  return request<undefined>('/me/password', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
}
