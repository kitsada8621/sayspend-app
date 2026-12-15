// The shape the API contract gives Money.
const MONEY = /^(0|[1-9]\d{0,15})(\.\d{1,2})?$/;

/** Whether the text is an amount of THB above zero with at most 2 decimals. */
export function isMoney(text: string) {
  // Above zero means a digit other than 0 somewhere.
  return MONEY.test(text) && /[1-9]/.test(text);
}
