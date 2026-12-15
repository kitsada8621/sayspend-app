import type { Occurrence } from '../types/occurrence';
import { request } from './client';

export function getOccurrences(month: string, page: number, pageSize: number) {
  return request<Occurrence[]>(`/months/${month}/occurrences?page=${page}&pageSize=${pageSize}`);
}
