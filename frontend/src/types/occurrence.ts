// A Fixed Cost as it appears in one Month. Amounts are decimal strings.
export interface Occurrence {
  fixedCostId: string;
  name: string;
  month: string;
  amount: string;
  // An Expense records it.
  recorded: boolean;
  expenseId?: string;
  // The Paid Status of that Expense, false while it is not recorded.
  paid: boolean;
  // Which installment this would be and how many there are: only with an end.
  installmentNumber?: number;
  installmentCount?: number;
}

/** The Occurrence an Expense records. */
export interface OccurrenceRef {
  fixedCostId: string;
  month: string;
}

export interface RecordItem {
  fixedCostId: string;
  amount: string;
  paid: boolean;
}

export interface RecordOccurrences {
  month: string;
  date: string;
  items: RecordItem[];
}
