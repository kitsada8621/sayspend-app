import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { listRecurring, removeRecurring, saveRecurring, setRecurringActive } from '../services/recurring';
import type { RecurringKind, RecurringValues } from '../types/recurring';
import { fieldErrorsOf } from './fieldErrors';
import { MONTH_SUMMARY_KEY } from './useMonthSummary';
import { OCCURRENCES_KEY } from './useOccurrences';

export function useRecurring(kind: RecurringKind, page: number, pageSize: number) {
  return useQuery({
    queryKey: [kind, page, pageSize],
    queryFn: () => listRecurring(kind, page, pageSize),
    // Keeps the list in place while the next page loads.
    placeholderData: keepPreviousData,
    retry: false,
  });
}

// Every change makes the list and the totals stale, also a refused one.
function useRecurringMutation<Variables>(kind: RecurringKind, mutationFn: (variables: Variables) => Promise<void>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn,
    onSettled: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: [kind] }),
        queryClient.invalidateQueries({ queryKey: [MONTH_SUMMARY_KEY] }),
        queryClient.invalidateQueries({ queryKey: [OCCURRENCES_KEY] }),
      ]),
  });
}

export function useSaveRecurring(kind: RecurringKind) {
  const mutation = useRecurringMutation(kind, ({ id, values }: { id?: string; values: RecurringValues }) =>
    saveRecurring(kind, id, values),
  );
  return { ...mutation, fieldErrors: fieldErrorsOf(mutation.error) };
}

export function useSetRecurringActive(kind: RecurringKind) {
  return useRecurringMutation(kind, ({ id, active }: { id: string; active: boolean }) => setRecurringActive(kind, id, active));
}

export function useRemoveRecurring(kind: RecurringKind) {
  return useRecurringMutation(kind, (id: string) => removeRecurring(kind, id));
}
