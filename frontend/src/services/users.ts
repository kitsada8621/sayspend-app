// The accounts an Admin manages.
import { deleteUser, getUsers, postInvitation, postPasswordReset, postUser, putUserStatus } from '../api/admin';
import type { PasswordResetMethod } from '../types/link';
import type { SettableStatus, UserPage } from '../types/user';

export async function listUsers(page: number, pageSize: number): Promise<UserPage> {
  const { data = [], meta } = await getUsers(page, pageSize);
  return { users: data, totalItems: Number(meta?.totalItems ?? 0) };
}

export async function createUser(email: string) {
  const { data } = await postUser(email.trim());
  return data;
}

export async function setUserStatus({ id, status }: { id: string; status: SettableStatus }) {
  await putUserStatus(id, status);
}

export async function removeUser(id: string) {
  await deleteUser(id);
}

export async function inviteUser(email: string) {
  const { data } = await postInvitation(email.trim());
  return data;
}

export async function resetPassword({ id, method }: { id: string; method: PasswordResetMethod }) {
  const { data } = await postPasswordReset(id, method);
  return data;
}
