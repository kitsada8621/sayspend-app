import { useQuery } from '@tanstack/react-query';
import { dashboardOf } from '../services/dashboard';

export function useDashboard(month: string) {
  return useQuery({ queryKey: ['dashboard', month], queryFn: () => dashboardOf(month), retry: false });
}
