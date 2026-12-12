// The totals of a Month of the logged-in User.
import { getMonthSummary } from '../api/months';

export async function monthSummary(month: string) {
  const { data } = await getMonthSummary(month);
  return data!;
}
