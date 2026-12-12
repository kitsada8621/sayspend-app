import type { IncomeInput } from '../types/income';
import { lengthOf } from './lengthOf';
import { isMoney } from './money';

// The API contract's limit, in characters.
const MAX_NAME_LENGTH = 100;

/** The i18n key of what is wrong with each field, if anything. */
export function incomeErrors({ name, amount }: IncomeInput) {
  const errors = new Map<string, string>();
  const length = lengthOf(name.trim());
  if (length === 0) errors.set('name', 'common:income.error.required');
  else if (length > MAX_NAME_LENGTH) errors.set('name', 'common:income.error.tooLong');

  if (!amount.trim()) errors.set('amount', 'common:income.error.required');
  else if (!isMoney(amount.trim())) errors.set('amount', 'common:income.error.amount');
  return errors;
}
