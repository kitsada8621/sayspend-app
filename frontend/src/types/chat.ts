import type { ExpenseInput } from './expense';
import type { Label } from './label';
import type { OccurrenceChanges } from './occurrence';
import type { RecurringInput } from './recurring';

export interface Conversation {
  id: string;
  // Missing until the first message.
  title?: string;
  createdAt: string;
  updatedAt: string;
}

// The fields of the record that a card is about. Each kind of record has those it uses: a
// Category or a Payment Method has a name only.
export interface ProposalValues {
  // An Occurrence names itself in its values before only.
  name?: string;
  amount?: string;
  date?: string;
  paid?: boolean;
  note?: string;
  // Fixed Cost. Missing means no end.
  installmentCount?: number;
  // Occurrence. Without an actual amount the estimate counts.
  month?: string;
  estimatedAmount?: string;
  actualAmount?: string;
}

/** A change the agent suggests. Nothing changes until the User confirms it. */
export interface Proposal {
  id: string;
  entity: 'expense' | 'occurrence' | 'fixedCost' | 'income' | 'category' | 'paymentMethod';
  action: 'create' | 'update' | 'delete';
  status: 'pending' | 'confirmed' | 'cancelled';
  requiresSecondConfirmation: boolean;
  targets?: { id: string; before: ProposalValues & { category?: Label; paymentMethod?: Label } }[];
  // A delete has none: it lists its targets only.
  after?: ProposalValues & { categoryId?: string; paymentMethodId?: string };
  newCategory?: { name: string };
  resolvedAt?: string;
}

/** What the User made of a Proposal in the form. */
export interface ProposalEdit {
  after: ExpenseInput | RecurringInput | OccurrenceChanges | { name: string };
  newCategory?: { name: string };
}

/** The body that confirms a Proposal: what the User edited, or the second yes to a delete. */
export type ProposalConfirmation = ProposalEdit | { secondConfirmation: true };

export interface ChatMessage {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  proposals?: Proposal[];
  createdAt: string;
}

export type ChatStatus = 'thinking' | 'searching' | 'writing';

export type ChatEvent =
  | { type: 'status'; status: ChatStatus }
  | { type: 'delta'; text: string }
  | { type: 'proposal'; proposal: Proposal }
  | { type: 'done'; messageId: string; conversation: Conversation }
  | { type: 'error'; code: string; message: string };
