// Invitations and Reset Links, as their recipient uses them.
import { getLink, postLinkPassword } from '../api/links';
import { ApiError } from '../api/client';

export async function checkLink(token: string) {
  const { data } = await getLink(token);
  if (!data) throw new ApiError(200, 'INTERNAL_ERROR', '');
  return data;
}

export async function acceptLink({ token, password }: { token: string; password: string }) {
  await postLinkPassword(token, password);
}

/** Whether the server said that this link will never work. Other failures may pass. */
export function isDeadLink(error: Error | null) {
  return error instanceof ApiError && (error.status === 404 || error.status === 422);
}
