import type { Proposal } from '../types/chat';
import { NEW, NONE, type Expense, type ExpenseInput } from '../types/expense';
import { today } from './date';
import { lengthOf } from './lengthOf';
import { isMoney } from './money';

// The limits of the API contract.
const MAX_NAME_LENGTH = 100;
const MAX_NOTE_LENGTH = 500;

export interface ExpenseValues {
  amount: string;
  name: string;
  date: string;
  categoryId: string;
  paymentMethodId: string;
  paid: boolean;
  note: string;
}

export function expenseValues(expense: Expense | null): ExpenseValues {
  return {
    amount: expense?.amount ?? '',
    name: expense?.name ?? '',
    date: expense?.date ?? today(),
    categoryId: expense?.category?.id ?? NONE,
    paymentMethodId: expense?.paymentMethod?.id ?? NONE,
    paid: expense?.paid ?? false,
    note: expense?.note ?? '',
  };
}

/** The form of an Expense as a card proposes it. */
export function proposalValues({ after = {}, newCategory }: Proposal): ExpenseValues {
  return {
    amount: after.amount ?? '',
    name: after.name ?? '',
    date: after.date ?? today(),
    categoryId: newCategory ? NEW : (after.categoryId ?? NONE),
    paymentMethodId: after.paymentMethodId ?? NONE,
    paid: after.paid ?? false,
    note: after.note ?? '',
  };
}

export function expenseInput(values: ExpenseValues): ExpenseInput {
  return {
    name: values.name.trim(),
    amount: values.amount.trim(),
    date: values.date,
    categoryId: values.categoryId === NONE || values.categoryId === NEW ? null : values.categoryId,
    paymentMethodId: values.paymentMethodId === NONE ? null : values.paymentMethodId,
    paid: values.paid,
    note: values.note.trim() || null,
  };
}

/** The i18n key of what is wrong with each field, if anything. */
export function expenseErrors(values: ExpenseValues) {
  const errors = new Map<string, string>();
  const name = lengthOf(values.name.trim());
  if (name === 0) errors.set('name', 'common:expense.error.required');
  else if (name > MAX_NAME_LENGTH) errors.set('name', 'common:expense.error.tooLong');

  const amount = values.amount.trim();
  if (!amount) errors.set('amount', 'common:expense.error.required');
  else if (!isMoney(amount)) errors.set('amount', 'common:expense.error.amount');

  if (!values.date) errors.set('date', 'common:expense.error.required');
  if (lengthOf(values.note.trim()) > MAX_NOTE_LENGTH) errors.set('note', 'common:expense.error.tooLong');
  return errors;
}
