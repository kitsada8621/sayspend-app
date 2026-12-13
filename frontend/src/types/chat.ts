import type { ExpenseInput } from './expense';
import type { Label } from './label';

export interface Conversation {
  id: string;
  // Missing until the first message.
  title?: string;
  createdAt: string;
  updatedAt: string;
}

// The fields of an Expense that a card is about. A Category has a name only.
export interface ProposalValues {
  name: string;
  amount?: string;
  date?: string;
  paid?: boolean;
  note?: string;
}

/** A change the agent suggests. Nothing changes until the User confirms it. */
export interface Proposal {
  id: string;
  entity: 'expense' | 'category';
  action: 'create' | 'update';
  status: 'pending' | 'confirmed' | 'cancelled';
  requiresSecondConfirmation: boolean;
  targets?: { id: string; before: ProposalValues & { category?: Label; paymentMethod?: Label } }[];
  after: ProposalValues & { categoryId?: string; paymentMethodId?: string };
  newCategory?: { name: string };
  resolvedAt?: string;
}

/** What the User made of a Proposal in the form. */
export interface ProposalEdit {
  after: ExpenseInput | { name: string };
  newCategory?: { name: string };
}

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
