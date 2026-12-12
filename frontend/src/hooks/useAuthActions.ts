import { useMutation } from '@tanstack/react-query';
import { changePassword, logIn, logOut } from '../services/session';
import { fieldErrorsOf } from './fieldErrors';

export function useLogin() {
  const mutation = useMutation({ mutationFn: logIn });
  return { ...mutation, fieldErrors: fieldErrorsOf(mutation.error) };
}

export function useChangePassword(onSuccess: () => void) {
  const mutation = useMutation({ mutationFn: changePassword, onSuccess });
  return { ...mutation, fieldErrors: fieldErrorsOf(mutation.error) };
}

export function useLogout() {
  return useMutation({ mutationFn: logOut });
}
