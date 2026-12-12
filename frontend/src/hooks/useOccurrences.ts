import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { listOccurrences, setOccurrence } from '../services/occurrences';
import type { OccurrenceChanges } from '../types/occurrence';
import type { RecurringKind } from '../types/recurring';
import { fieldErrorsOf } from './fieldErrors';
import { MONTH_SUMMARY_KEY } from './useMonthSummary';

/** Whatever changes a Fixed Cost invalidates this. */
export const OCCURRENCES_KEY = 'occurrences';

export function useOccurrences(month: string, page: number, pageSize: number) {
  return useQuery({
    queryKey: [OCCURRENCES_KEY, month, page, pageSize],
    queryFn: () => listOccurrences(month, page, pageSize),
    // Keeps the list in place while the next page loads.
    placeholderData: keepPreviousData,
    retry: false,
  });
}

export function useSetOccurrence() {
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: ({ fixedCostId, month, changes }: { fixedCostId: string; month: string; changes: OccurrenceChanges }) =>
      setOccurrence(fixedCostId, month, changes),
    // A tick can end or reopen a Fixed Cost, so later Months and totals are stale too, also
    // after a refused change.
    onSettled: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: [OCCURRENCES_KEY] }),
        queryClient.invalidateQueries({ queryKey: [MONTH_SUMMARY_KEY] }),
        // The kind of a Fixed Cost list, which shows the installments remaining.
        queryClient.invalidateQueries({ queryKey: ['fixedCost' satisfies RecurringKind] }),
      ]),
  });
  return { ...mutation, fieldErrors: fieldErrorsOf(mutation.error) };
}
