import type { Label } from './label';

// An Income or a Fixed Cost: set up once, counted in every Month in which it is Active.
export type RecurringKind = 'income' | 'fixedCost';

export interface Recurring {
  id: string;
  name: string;
  // The amount in effect in the current Month, as a decimal string.
  amount: string;
  // Income: whether it counts in the current Month. Fixed cost: whether it is switched on.
  active: boolean;
  // Both only on a Fixed cost that has an end.
  installmentCount?: number;
  installmentsRemaining?: number;
  // Only on a Fixed cost, and only when it has one.
  category?: Label;
  paymentMethod?: Label;
}

// What the form holds.
export interface RecurringValues {
  name: string;
  amount: string;
  // Fixed cost only. Empty means no end.
  installmentCount: string;
  // Fixed cost only: a label id, or NONE. Absent where the form does not offer them.
  categoryId?: string;
  paymentMethodId?: string;
}

export interface RecurringInput {
  name: string;
  amount: string;
  // Fixed cost only. Null means no end.
  installmentCount?: number | null;
  // Fixed cost only. Null clears it.
  categoryId?: string | null;
  paymentMethodId?: string | null;
}
