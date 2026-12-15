import type { LinkInfo } from '../types/link';
import { request } from './client';

const path = (token: string) => `/auth/links/${encodeURIComponent(token)}`;

export function getLink(token: string) {
  return request<LinkInfo>(path(token));
}

export function postLinkPassword(token: string, password: string) {
  return request<undefined>(path(token), {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ password }),
  });
}
