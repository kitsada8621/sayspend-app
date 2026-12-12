import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { listExpenses, removeExpense, saveExpense } from '../services/expenses';
import type { ExpenseFilter, ExpenseInput } from '../types/expense';
import { fieldErrorsOf } from './fieldErrors';
import { MONTH_SUMMARY_KEY } from './useMonthSummary';

export function useExpenses(filter: ExpenseFilter, page: number, pageSize: number) {
  const list = useQuery({
    queryKey: ['expenses', filter, page, pageSize],
    queryFn: () => listExpenses(filter, page, pageSize),
    // Keeps the list in place while the next one loads.
    placeholderData: keepPreviousData,
    retry: false,
  });
  return { ...list, fieldErrors: fieldErrorsOf(list.error) };
}

// Every change makes the lists and the totals stale, also a refused one: another tab may have got there first.
function useExpenseMutation<Variables>(mutationFn: (variables: Variables) => Promise<void>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn,
    onSettled: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: ['expenses'] }),
        queryClient.invalidateQueries({ queryKey: [MONTH_SUMMARY_KEY] }),
      ]),
  });
}

export function useSaveExpense() {
  const mutation = useExpenseMutation(({ id, input }: { id?: string; input: ExpenseInput }) => saveExpense(id, input));
  return { ...mutation, fieldErrors: fieldErrorsOf(mutation.error) };
}

export function useRemoveExpense() {
  return useExpenseMutation(removeExpense);
}
