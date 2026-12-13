// The Proposals of the logged-in User.
import { postProposalCancel, postProposalConfirm } from '../api/proposals';
import type { ProposalConfirmation } from '../types/chat';

/** Confirms a Proposal, as the body says, or cancels it. It returns the Proposal as it is then. */
export async function resolveProposal(id: string, decision: 'confirm' | 'cancel', body?: ProposalConfirmation) {
  const { data } = decision === 'confirm' ? await postProposalConfirm(id, body) : await postProposalCancel(id);
  if (!data) throw new Error('proposal response without data');
  return data;
}
