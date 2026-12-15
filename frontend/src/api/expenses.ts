import type { Expense, ExpenseInput } from '../types/expense';
import type { RecordOccurrences } from '../types/occurrence';
import { jsonBody, request } from './client';

export function getExpenses(query: URLSearchParams) {
  return request<Expense[]>(`/expenses?${query}`);
}

export function postExpense(input: ExpenseInput) {
  return request<Expense>('/expenses', jsonBody('POST', input));
}

export function putExpense(id: string, input: ExpenseInput) {
  return request<Expense>(`/expenses/${id}`, jsonBody('PUT', input));
}

export function deleteExpense(id: string) {
  return request<undefined>(`/expenses/${id}`, { method: 'DELETE' });
}

export function postOccurrences(body: RecordOccurrences) {
  return request<Expense[]>('/expenses/from-occurrences', jsonBody('POST', body));
}
