// The Dashboard of the logged-in User.
import { getDashboard } from '../api/dashboard';

export async function dashboardOf(month: string) {
  const { data } = await getDashboard(month);
  return data!;
}
