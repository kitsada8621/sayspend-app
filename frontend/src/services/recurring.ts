// The Incomes and Fixed Costs of the logged-in User.
import { deleteRecurring, getRecurring, patchRecurring, postRecurring, putRecurringActive } from '../api/recurring';
import type { RecurringInput, RecurringKind, RecurringValues } from '../types/recurring';

export async function listRecurring(kind: RecurringKind, page: number, pageSize: number) {
  const { data = [], meta } = await getRecurring(kind, page, pageSize);
  return { items: data, totalItems: Number(meta?.totalItems ?? 0) };
}

// Without an id it creates one.
export async function saveRecurring(kind: RecurringKind, id: string | undefined, values: RecurringValues) {
  const input: RecurringInput = { name: values.name.trim(), amount: values.amount.trim() };
  // The API refuses the field on an Income.
  if (kind === 'fixedCost') {
    const count = values.installmentCount.trim();
    input.installmentCount = count ? Number(count) : null;
  }
  if (id) await patchRecurring(kind, id, input);
  else await postRecurring(kind, input);
}

export async function setRecurringActive(kind: RecurringKind, id: string, active: boolean) {
  await putRecurringActive(kind, id, active);
}

export async function removeRecurring(kind: RecurringKind, id: string) {
  await deleteRecurring(kind, id);
}
