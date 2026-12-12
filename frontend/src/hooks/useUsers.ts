import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { createUser, inviteUser, listUsers, removeUser, resetPassword, setUserStatus } from '../services/users';
import { fieldErrorsOf } from './fieldErrors';

const KEY = ['admin', 'users'];

export function useUsers(page: number, pageSize: number) {
  return useQuery({
    queryKey: [...KEY, page, pageSize],
    queryFn: () => listUsers(page, pageSize),
    // Keeps the table in place while the next page loads.
    placeholderData: keepPreviousData,
    retry: false,
  });
}

// Every change makes the list stale, also a refused one: someone else may have got there first.
function useUserMutation<Variables, Result>(mutationFn: (variables: Variables) => Promise<Result>) {
  const queryClient = useQueryClient();
  return useMutation({ mutationFn, onSettled: () => queryClient.invalidateQueries({ queryKey: KEY }) });
}

export function useCreateUser() {
  const mutation = useUserMutation(createUser);
  return { ...mutation, fieldErrors: fieldErrorsOf(mutation.error) };
}

export function useSetUserStatus() {
  return useUserMutation(setUserStatus);
}

export function useRemoveUser() {
  return useUserMutation(removeUser);
}

export function useInviteUser() {
  const mutation = useUserMutation(inviteUser);
  return { ...mutation, fieldErrors: fieldErrorsOf(mutation.error) };
}

export function useResetPassword() {
  return useUserMutation(resetPassword);
}
