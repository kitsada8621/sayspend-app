import { useQuery } from '@tanstack/react-query';
import { monthSummary } from '../services/months';

/** Whatever changes a total invalidates this. */
export const MONTH_SUMMARY_KEY = 'month-summary';

export function useMonthSummary(month: string) {
  return useQuery({ queryKey: [MONTH_SUMMARY_KEY, month], queryFn: () => monthSummary(month), retry: false });
}
