import type { Dashboard } from '../types/dashboard';
import { request } from './client';

export function getDashboard(month: string) {
  return request<Dashboard>(`/dashboard?month=${month}`);
}
