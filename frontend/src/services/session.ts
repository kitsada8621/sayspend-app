// Who is logged in on this tab.
import { postLogin, postLogout } from '../api/auth';
import { ApiError, onSessionExpired, refreshSession, setAccessToken } from '../api/client';
import { putMe, putMyPassword } from '../api/me';
import type { AuthToken, ChangePasswordRequest, LoginRequest, User } from '../types/auth';

export type Session = { status: 'loading' | 'anonymous' } | { status: 'authenticated'; user: User };

let session: Session = { status: 'loading' };
let restoring = false;
const listeners = new Set<() => void>();
const endListeners = new Set<() => void>();

function set(next: Session) {
  const ended = session.status === 'authenticated' && next.status !== 'authenticated';
  session = next;
  if (ended) endListeners.forEach((listener) => listener());
  listeners.forEach((listener) => listener());
}

function start({ accessToken, user }: AuthToken) {
  setAccessToken(accessToken);
  set({ status: 'authenticated', user });
}

function end() {
  setAccessToken(null);
  set({ status: 'anonymous' });
}

onSessionExpired(end);

export function getSession() {
  return session;
}

export function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => void listeners.delete(listener);
}

export function onSessionEnd(listener: () => void) {
  endListeners.add(listener);
  return () => void endListeners.delete(listener);
}

/** After a reload the access token is gone, so ask for a new one with the refresh cookie. */
export function restoreSession() {
  if (restoring || session.status !== 'loading') return;
  restoring = true;
  refreshSession()
    .then(start)
    .catch(end)
    .finally(() => (restoring = false));
}

export async function logIn(credentials: LoginRequest) {
  const { data } = await postLogin(credentials);
  if (data) start(data);
}

/** The server ends the other sessions and gives this browser a new refresh cookie. */
export async function changePassword(body: ChangePasswordRequest) {
  await putMyPassword(body);
}

/** Sets the display name of the User, an empty one clearing it, and shows it from now on. */
export async function updateDisplayName(displayName: string) {
  const { data } = await putMe(displayName.trim());
  if (data && session.status === 'authenticated') set({ status: 'authenticated', user: data });
}

/** Fails, and keeps the User logged in, when the server could not revoke the session. */
export async function logOut() {
  try {
    await postLogout();
  } catch (error) {
    if (session.status === 'authenticated') {
      if (!isRefused(error)) throw error;
      // This access token is no longer accepted: revoke the session with a new one.
      try {
        await refreshSession();
        await postLogout();
      } catch (retry) {
        if (!isRefused(retry)) throw retry;
      }
    }
  }
  end();
}

// A refusal means there is no session left to revoke.
function isRefused(error: unknown) {
  return error instanceof ApiError && error.status === 401;
}

/** Forgets everything, as a page reload does. For tests. */
export function resetSession() {
  setAccessToken(null);
  restoring = false;
  session = { status: 'loading' };
}
