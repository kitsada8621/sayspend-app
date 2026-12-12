import type { Occurrence, OccurrenceChanges } from '../types/occurrence';
import { jsonBody, request } from './client';

export function getOccurrences(month: string, page: number, pageSize: number) {
  return request<Occurrence[]>(`/months/${month}/occurrences?page=${page}&pageSize=${pageSize}`);
}

export function patchOccurrence(fixedCostId: string, month: string, changes: OccurrenceChanges) {
  return request<Occurrence>(`/fixed-costs/${fixedCostId}/occurrences/${month}`, jsonBody('PATCH', changes));
}
