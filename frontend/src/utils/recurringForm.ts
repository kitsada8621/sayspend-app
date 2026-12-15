import type { RecurringInput, RecurringKind, RecurringValues } from '../types/recurring';
import { NONE } from '../types/expense';
import { lengthOf } from './lengthOf';
import { isMoney } from './money';

// The API contract's limits.
const MAX_NAME_LENGTH = 100;
const MAX_INSTALLMENT_COUNT = 600;

/** The i18n key of what is wrong with each field, if anything. */
export function recurringErrors({ name, amount, installmentCount }: RecurringValues) {
  const errors = new Map<string, string>();
  const length = lengthOf(name.trim());
  if (length === 0) errors.set('name', 'common:recurring.error.required');
  else if (length > MAX_NAME_LENGTH) errors.set('name', 'common:recurring.error.tooLong');

  if (!amount.trim()) errors.set('amount', 'common:recurring.error.required');
  else if (!isMoney(amount.trim())) errors.set('amount', 'common:recurring.error.amount');

  const count = installmentCount.trim();
  if (count && !(/^[1-9]\d*$/.test(count) && Number(count) <= MAX_INSTALLMENT_COUNT)) {
    errors.set('installmentCount', 'common:recurring.error.installmentCount');
  }
  return errors;
}

export function recurringInput(kind: RecurringKind, values: RecurringValues): RecurringInput {
  const input: RecurringInput = { name: values.name.trim(), amount: values.amount.trim() };
  // The API refuses the field on an Income.
  if (kind === 'fixedCost') {
    const count = values.installmentCount.trim();
    input.installmentCount = count ? Number(count) : null;
    if (values.categoryId !== undefined) input.categoryId = values.categoryId === NONE ? null : values.categoryId;
    if (values.paymentMethodId !== undefined) input.paymentMethodId = values.paymentMethodId === NONE ? null : values.paymentMethodId;
  }
  return input;
}
