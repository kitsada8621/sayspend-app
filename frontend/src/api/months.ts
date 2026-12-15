import type { MonthSummary } from '../types/month';
import { request } from './client';

export function getMonthSummary(month: string) {
  return request<MonthSummary>(`/months/${month}/summary`);
}
