import type { Label, LabelKind } from '../types/label';
import { jsonBody, request } from './client';

const PATHS: Record<LabelKind, string> = { category: '/categories', paymentMethod: '/payment-methods' };

export function getLabels(kind: LabelKind, page: number, pageSize: number) {
  return request<Label[]>(`${PATHS[kind]}?page=${page}&pageSize=${pageSize}`);
}

export function postLabel(kind: LabelKind, name: string) {
  return request<Label>(PATHS[kind], jsonBody('POST', { name }));
}

export function putLabel(kind: LabelKind, id: string, name: string) {
  return request<Label>(`${PATHS[kind]}/${id}`, jsonBody('PUT', { name }));
}

export function deleteLabel(kind: LabelKind, id: string) {
  return request<undefined>(`${PATHS[kind]}/${id}`, { method: 'DELETE' });
}
