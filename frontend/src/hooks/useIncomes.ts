import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { listIncomes, removeIncome, saveIncome, setIncomeActive } from '../services/incomes';
import type { IncomeInput } from '../types/income';
import { fieldErrorsOf } from './fieldErrors';
import { MONTH_SUMMARY_KEY } from './useMonthSummary';

export function useIncomes(page: number, pageSize: number) {
  return useQuery({
    queryKey: ['incomes', page, pageSize],
    queryFn: () => listIncomes(page, pageSize),
    // Keeps the list in place while the next page loads.
    placeholderData: keepPreviousData,
    retry: false,
  });
}

// Every change makes the list and the totals stale, also a refused one.
function useIncomeMutation<Variables>(mutationFn: (variables: Variables) => Promise<void>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn,
    onSettled: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: ['incomes'] }),
        queryClient.invalidateQueries({ queryKey: [MONTH_SUMMARY_KEY] }),
      ]),
  });
}

export function useSaveIncome() {
  const mutation = useIncomeMutation(({ id, input }: { id?: string; input: IncomeInput }) => saveIncome(id, input));
  return { ...mutation, fieldErrors: fieldErrorsOf(mutation.error) };
}

export function useSetIncomeActive() {
  return useIncomeMutation(({ id, active }: { id: string; active: boolean }) => setIncomeActive(id, active));
}

export function useRemoveIncome() {
  return useIncomeMutation(removeIncome);
}
