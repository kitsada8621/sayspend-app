import type { ChangePasswordRequest, User } from '../types/auth';
import { jsonBody, request } from './client';

export function putMyPassword(body: ChangePasswordRequest) {
  return request<undefined>('/me/password', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
}

/** An empty name clears the display name. */
export function putMe(displayName: string) {
  return request<User>('/me', jsonBody('PUT', { displayName }));
}
