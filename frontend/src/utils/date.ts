// Days are YYYY-MM-DD and Months YYYY-MM. The browser's clock says which one is now.
const two = (value: number) => String(value).padStart(2, '0');

export function today() {
  const now = new Date();
  return `${now.getFullYear()}-${two(now.getMonth() + 1)}-${two(now.getDate())}`;
}

/** The day `by` days after `day`; a negative `by` goes back. */
export function shiftDay(day: string, by: number) {
  const [year, month, date] = day.split('-').map(Number);
  const shifted = new Date(Date.UTC(year, month - 1, date + by));
  return shifted.toISOString().slice(0, 10);
}

export function currentMonth() {
  return today().slice(0, 7);
}

export function monthOf(year: number, month: number) {
  // Counts the month from 1, and carries over into the neighbouring years.
  const index = year * 12 + month - 1;
  return `${Math.floor(index / 12)}-${two((index % 12) + 1)}`;
}

export function shiftMonth(value: string, by: number) {
  const [year, month] = value.split('-').map(Number);
  return monthOf(year, month + by);
}

export const AGE_GROUPS = ['today', 'yesterday', 'lastWeek', 'older'] as const;

export type AgeGroup = (typeof AGE_GROUPS)[number];

/** How long ago an instant was, in days of the User's own calendar. */
export function ageGroupOf(timestamp: string, now = new Date()): AgeGroup {
  // Calendar days, so that a clock change does not count as part of a day.
  const dayNumber = (at: Date) => Date.UTC(at.getFullYear(), at.getMonth(), at.getDate()) / 86_400_000;
  const age = dayNumber(now) - dayNumber(new Date(timestamp));
  if (age <= 0) return 'today';
  if (age === 1) return 'yesterday';
  return age <= 7 ? 'lastWeek' : 'older';
}
