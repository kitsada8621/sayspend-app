/** An amount of THB. The text goes to Intl as it is, so no precision is lost. */
export function formatMoney(amount: string, language: string) {
  return new Intl.NumberFormat(language, { style: 'currency', currency: 'THB' }).format(amount as Intl.StringNumericLiteral);
}

// A day or a Month has no timezone, so both are read and written as UTC.
function formatDate(value: string, language: string, options: Intl.DateTimeFormatOptions) {
  return new Intl.DateTimeFormat(language, { ...options, timeZone: 'UTC' }).format(new Date(value));
}

export function formatDay(day: string, language: string) {
  return formatDate(day, language, { day: 'numeric', month: 'short', year: 'numeric' });
}

/** The day of an instant, in the User's own timezone. */
export function formatTimestampDay(timestamp: string, language: string) {
  return new Intl.DateTimeFormat(language, { day: 'numeric', month: 'short', year: 'numeric' }).format(new Date(timestamp));
}

export function formatMonth(month: string, language: string) {
  return formatDate(`${month}-01`, language, { month: 'long', year: 'numeric' });
}

export function formatMonthName(month: string, language: string) {
  return formatDate(`${month}-01`, language, { month: 'short' });
}

export function formatYear(month: string, language: string) {
  return formatDate(`${month}-01`, language, { year: 'numeric' });
}
