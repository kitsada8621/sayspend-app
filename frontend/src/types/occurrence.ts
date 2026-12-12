// A Fixed Cost as it appears in one Month. Amounts are decimal strings.
export interface Occurrence {
  fixedCostId: string;
  name: string;
  month: string;
  estimatedAmount: string;
  // Only once the User has set it.
  actualAmount?: string;
  // The actual amount, or else the estimate. This is what the totals count.
  effectiveAmount: string;
  paid: boolean;
  // Which installment this would be, how many there are and how many remain: only with an end.
  installmentNumber?: number;
  installmentCount?: number;
  installmentsPaid: number;
  installmentsRemaining?: number;
}

/** What to record. A null actualAmount goes back to the estimate. */
export interface OccurrenceChanges {
  paid?: boolean;
  actualAmount?: string | null;
}
