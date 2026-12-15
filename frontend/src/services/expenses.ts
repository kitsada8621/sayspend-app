// The Expenses of the logged-in User.
import { deleteExpense, getExpenses, postExpense, postOccurrences, putExpense } from '../api/expenses';
import type { ExpenseFilter, ExpenseInput } from '../types/expense';
import type { RecordOccurrences } from '../types/occurrence';

export async function listExpenses(filter: ExpenseFilter, page: number, pageSize: number) {
  const query = new URLSearchParams();
  const add = (name: string, value: string) => value && query.set(name, value);
  // The API takes a Month or a range, not both.
  if (filter.from || filter.to) {
    add('from', filter.from);
    add('to', filter.to);
  } else {
    add('month', filter.month);
  }
  // A parameter repeated once per value.
  filter.categoryIds.forEach((id) => query.append('categoryId', id));
  filter.paymentMethodIds.forEach((id) => query.append('paymentMethodId', id));
  add('paid', filter.paid);
  query.set('page', String(page));
  query.set('pageSize', String(pageSize));

  const { data = [], meta } = await getExpenses(query);
  return { expenses: data, totalItems: Number(meta?.totalItems ?? 0), totalAmount: String(meta?.totalAmount ?? '0') };
}

// Without an id it creates one.
export async function saveExpense(id: string | undefined, input: ExpenseInput) {
  if (id) await putExpense(id, input);
  else await postExpense(input);
}

export async function removeExpense(id: string) {
  await deleteExpense(id);
}

// Records the Occurrences of a Month as Expenses, all or none.
export async function recordOccurrences(body: RecordOccurrences) {
  await postOccurrences(body);
}
