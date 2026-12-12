/** The totals of a Month, as decimal strings. leftover can be negative. */
export interface MonthSummary {
  month: string;
  income: string;
  fixedCost: string;
  expense: string;
  spending: string;
  leftover: string;
}
