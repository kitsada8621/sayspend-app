import { Navigate, Outlet } from 'react-router';
import { useSession } from '../hooks/useSession';

// Only the route guard, below RequireAuth: the API checks the role itself.
export function RequireAdmin() {
  const session = useSession();
  if (session.status !== 'authenticated' || session.user.role !== 'admin') return <Navigate to="/" replace />;
  return <Outlet />;
}
