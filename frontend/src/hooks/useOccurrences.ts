import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { listOccurrences } from '../services/occurrences';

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
