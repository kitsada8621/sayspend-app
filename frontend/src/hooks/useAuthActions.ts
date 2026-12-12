import { useMutation } from '@tanstack/react-query';
import { changePassword, logIn, logOut } from '../services/session';
import type { ApiFieldError } from '../types/api';

// Only an error the server answered with carries field errors.
function fieldErrorsOf(error: Error | null) {
  const failure = error as { errors?: ApiFieldError[] } | null;
  return new Map(failure?.errors?.map((field) => [field.field, field.message]));
}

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
