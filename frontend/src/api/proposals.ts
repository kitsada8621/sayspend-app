import type { Proposal, ProposalConfirmation } from '../types/chat';
import { jsonBody, request } from './client';

export function postProposalConfirm(id: string, body?: ProposalConfirmation) {
  return request<Proposal>(`/proposals/${id}/confirm`, body ? jsonBody('POST', body) : { method: 'POST' });
}

export function postProposalCancel(id: string) {
  return request<Proposal>(`/proposals/${id}/cancel`, { method: 'POST' });
}
