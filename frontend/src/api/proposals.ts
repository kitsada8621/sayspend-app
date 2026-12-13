import type { Proposal, ProposalEdit } from '../types/chat';
import { jsonBody, request } from './client';

export function postProposalConfirm(id: string, edit?: ProposalEdit) {
  return request<Proposal>(`/proposals/${id}/confirm`, edit ? jsonBody('POST', edit) : { method: 'POST' });
}

export function postProposalCancel(id: string) {
  return request<Proposal>(`/proposals/${id}/cancel`, { method: 'POST' });
}
