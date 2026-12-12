import type { Label } from './label';
import type { MonthSummary } from './month';

export interface PieSlice {
  kind: 'category' | 'uncategorized' | 'fixedCost';
  // Only of a slice of kind category.
  category?: Label;
  amount: string;
  percent: number;
}

export interface MonthBar {
  month: string;
  income: string;
  spending: string;
}

export interface Dashboard {
  summary: MonthSummary;
  // Empty when nothing was spent.
  pie: PieSlice[];
  // The six Months ending at the one asked for, oldest first.
  bars: MonthBar[];
}
