import { useMutation } from '@tanstack/react-query';
import { logIn, logOut } from '../services/session';
import type { ApiFieldError } from '../types/api';

export function useLogin() {
  const mutation = useMutation({ mutationFn: logIn });
  // Only an error the server answered with carries field errors.
  const failure = mutation.error as { errors?: ApiFieldError[] } | null;
  return { ...mutation, fieldErrors: new Map(failure?.errors?.map((error) => [error.field, error.message])) };
}

export function useLogout() {
  return useMutation({ mutationFn: logOut });
}
