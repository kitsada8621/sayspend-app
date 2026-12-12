import type { Income, IncomeInput } from '../types/income';
import { jsonBody, request } from './client';

export function getIncomes(page: number, pageSize: number) {
  return request<Income[]>(`/incomes?page=${page}&pageSize=${pageSize}`);
}

export function postIncome(input: IncomeInput) {
  return request<Income>('/incomes', jsonBody('POST', input));
}

export function patchIncome(id: string, input: IncomeInput) {
  return request<Income>(`/incomes/${id}`, jsonBody('PATCH', input));
}

export function putIncomeActive(id: string, active: boolean) {
  return request<Income>(`/incomes/${id}/active`, jsonBody('PUT', { active }));
}

export function deleteIncome(id: string) {
  return request<undefined>(`/incomes/${id}`, { method: 'DELETE' });
}
