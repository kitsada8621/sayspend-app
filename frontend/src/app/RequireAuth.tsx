import { Navigate, Outlet, useLocation } from 'react-router';
import { SessionLoading } from '../components/SessionLoading';
import { useSession } from '../hooks/useSession';

// Only the route guard: the API checks every request itself.
export function RequireAuth() {
  const session = useSession();
  const location = useLocation();

  if (session.status === 'loading') return <SessionLoading />;
  if (session.status === 'anonymous') return <Navigate to="/login" replace state={{ from: location.pathname }} />;
  return <Outlet />;
}
