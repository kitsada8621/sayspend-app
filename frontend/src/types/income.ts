export interface Income {
  id: string;
  name: string;
  // The amount in effect in the current Month, as a decimal string.
  amount: string;
  // Whether it counts in the current Month.
  active: boolean;
}

export interface IncomeInput {
  name: string;
  amount: string;
}
