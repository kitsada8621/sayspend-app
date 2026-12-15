import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { listExpenses, recordOccurrences, removeExpense, saveExpense } from '../services/expenses';
import type { ExpenseFilter, ExpenseInput } from '../types/expense';
import type { RecordOccurrences } from '../types/occurrence';
import type { RecurringKind } from '../types/recurring';
import { fieldErrorsOf } from './fieldErrors';
import { MONTH_SUMMARY_KEY } from './useMonthSummary';
import { OCCURRENCES_KEY } from './useOccurrences';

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
// An Expense may record an Occurrence, so the Occurrences and the installments of Fixed Costs are stale too.
function useExpenseMutation<Variables>(mutationFn: (variables: Variables) => Promise<void>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn,
    onSettled: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: ['expenses'] }),
        queryClient.invalidateQueries({ queryKey: [MONTH_SUMMARY_KEY] }),
        queryClient.invalidateQueries({ queryKey: [OCCURRENCES_KEY] }),
        queryClient.invalidateQueries({ queryKey: ['fixedCost' satisfies RecurringKind] }),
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

export function useRecordOccurrences() {
  const mutation = useExpenseMutation((body: RecordOccurrences) => recordOccurrences(body));
  return { ...mutation, fieldErrors: fieldErrorsOf(mutation.error) };
}
