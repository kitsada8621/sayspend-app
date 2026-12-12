// The accounts an Admin manages.
import { deleteUser, getUsers, postUser, putUserStatus } from '../api/admin';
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
