/**
 * The totals of a Month, as decimal strings. leftover can be negative. fixedCostUnrecorded is
 * information only and is never in spending or leftover.
 */
export interface MonthSummary {
  month: string;
  income: string;
  expense: string;
  spending: string;
  leftover: string;
  fixedCostUnrecorded: string;
}
