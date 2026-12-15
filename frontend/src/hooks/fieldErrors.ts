import type { ApiFieldError } from '../types/api';

// Only an error the server answered with carries field errors.
export function fieldErrorsOf(error: Error | null) {
  const failure = error as { errors?: ApiFieldError[] } | null;
  return new Map(failure?.errors?.map((field) => [field.field, field.message]));
}
