// Days are YYYY-MM-DD and Months YYYY-MM. The browser's clock says which one is now.
const two = (value: number) => String(value).padStart(2, '0');

export function today() {
  const now = new Date();
  return `${now.getFullYear()}-${two(now.getMonth() + 1)}-${two(now.getDate())}`;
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
