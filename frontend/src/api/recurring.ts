import type { Recurring, RecurringInput, RecurringKind } from '../types/recurring';
import { jsonBody, request } from './client';

const PATHS = { income: '/incomes', fixedCost: '/fixed-costs' } as const;

export function getRecurring(kind: RecurringKind, page: number, pageSize: number) {
  return request<Recurring[]>(`${PATHS[kind]}?page=${page}&pageSize=${pageSize}`);
}

export function postRecurring(kind: RecurringKind, input: RecurringInput) {
  return request<Recurring>(PATHS[kind], jsonBody('POST', input));
}

export function patchRecurring(kind: RecurringKind, id: string, input: RecurringInput) {
  return request<Recurring>(`${PATHS[kind]}/${id}`, jsonBody('PATCH', input));
}

export function putRecurringActive(kind: RecurringKind, id: string, active: boolean) {
  return request<Recurring>(`${PATHS[kind]}/${id}/active`, jsonBody('PUT', { active }));
}

export function deleteRecurring(kind: RecurringKind, id: string) {
  return request<undefined>(`${PATHS[kind]}/${id}`, { method: 'DELETE' });
}
