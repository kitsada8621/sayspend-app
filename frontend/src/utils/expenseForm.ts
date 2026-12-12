import { NONE, type Expense, type ExpenseInput } from '../types/expense';
import { today } from './date';
import { lengthOf } from './lengthOf';

// The limits of the API contract.
const MAX_NAME_LENGTH = 100;
const MAX_NOTE_LENGTH = 500;
const MONEY = /^(0|[1-9]\d{0,15})(\.\d{1,2})?$/;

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

export function expenseInput(values: ExpenseValues): ExpenseInput {
  return {
    name: values.name.trim(),
    amount: values.amount.trim(),
    date: values.date,
    categoryId: values.categoryId === NONE ? null : values.categoryId,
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
  // Above zero means a digit other than 0 somewhere.
  else if (!MONEY.test(amount) || !/[1-9]/.test(amount)) errors.set('amount', 'common:expense.error.amount');

  if (!values.date) errors.set('date', 'common:expense.error.required');
  if (lengthOf(values.note.trim()) > MAX_NOTE_LENGTH) errors.set('note', 'common:expense.error.tooLong');
  return errors;
}
