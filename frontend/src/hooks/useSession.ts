import { useEffect, useSyncExternalStore } from 'react';
import { getSession, restoreSession, subscribe } from '../services/session';

export function useSession() {
  const session = useSyncExternalStore(subscribe, getSession);
  useEffect(() => {
    if (session.status === 'loading') restoreSession();
  }, [session.status]);
  return session;
}
