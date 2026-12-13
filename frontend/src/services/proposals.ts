// The Proposals of the logged-in User.
import { postProposalCancel, postProposalConfirm } from '../api/proposals';
import type { ProposalEdit } from '../types/chat';

/** Confirms a Proposal, as proposed or as edited, or cancels it. It returns the Proposal as it is then. */
export async function resolveProposal(id: string, decision: 'confirm' | 'cancel', edit?: ProposalEdit) {
  const { data } = decision === 'confirm' ? await postProposalConfirm(id, edit) : await postProposalCancel(id);
  if (!data) throw new Error('proposal response without data');
  return data;
}
