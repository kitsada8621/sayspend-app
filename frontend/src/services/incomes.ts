// The Incomes of the logged-in User.
import { deleteIncome, getIncomes, patchIncome, postIncome, putIncomeActive } from '../api/incomes';
import type { IncomeInput } from '../types/income';

export async function listIncomes(page: number, pageSize: number) {
  const { data = [], meta } = await getIncomes(page, pageSize);
  return { incomes: data, totalItems: Number(meta?.totalItems ?? 0) };
}

// Without an id it creates one.
export async function saveIncome(id: string | undefined, { name, amount }: IncomeInput) {
  const input = { name: name.trim(), amount: amount.trim() };
  if (id) await patchIncome(id, input);
  else await postIncome(input);
}

export async function setIncomeActive(id: string, active: boolean) {
  await putIncomeActive(id, active);
}

export async function removeIncome(id: string) {
  await deleteIncome(id);
}
