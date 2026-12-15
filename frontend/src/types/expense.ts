import type { Label } from './label';

export interface Expense {
  id: string;
  name: string;
  // Money is a decimal string, never a number.
  amount: string;
  // YYYY-MM-DD
  date: string;
  category?: Label;
  paymentMethod?: Label;
  paid: boolean;
  note?: string;
  createdAt: string;
  updatedAt: string;
}

export interface ExpenseInput {
  name: string;
  amount: string;
  date: string;
  categoryId: string | null;
  paymentMethodId: string | null;
  paid: boolean;
  note: string | null;
}

/** The value of a filter or a field that means "without one". */
export const NONE = 'none';
/** The Category a card proposes, which does not exist yet. */
export const NEW = 'new';

export interface ExpenseFilter {
  // YYYY-MM, used while there is no range.
  month: string;
  from: string;
  to: string;
  // Empty keeps all.
  categoryIds: string[];
  paymentMethodIds: string[];
  paid: '' | 'true' | 'false';
}
