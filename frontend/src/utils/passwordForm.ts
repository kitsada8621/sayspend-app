// The limits come from the API contract.
const MIN_LENGTH = 8;
const MAX_LENGTH = 128;

export interface PasswordForm {
  currentPassword: string;
  newPassword: string;
  confirmPassword: string;
}

export type PasswordErrors = Partial<Record<keyof PasswordForm, 'required' | 'tooShort' | 'tooLong' | 'mismatch'>>;

// The server counts characters, not UTF-16 units.
const lengthOf = (value: string) => [...value].length;

export function checkNewPassword(newPassword: string, confirmPassword: string): Omit<PasswordErrors, 'currentPassword'> {
  const errors: PasswordErrors = {};
  if (!newPassword) errors.newPassword = 'required';
  else if (lengthOf(newPassword) < MIN_LENGTH) errors.newPassword = 'tooShort';
  else if (lengthOf(newPassword) > MAX_LENGTH) errors.newPassword = 'tooLong';
  if (!confirmPassword) errors.confirmPassword = 'required';
  else if (confirmPassword !== newPassword) errors.confirmPassword = 'mismatch';
  return errors;
}

export function checkPasswordForm({ currentPassword, newPassword, confirmPassword }: PasswordForm): PasswordErrors {
  const errors: PasswordErrors = checkNewPassword(newPassword, confirmPassword);
  if (!currentPassword) errors.currentPassword = 'required';
  else if (lengthOf(currentPassword) > MAX_LENGTH) errors.currentPassword = 'tooLong';
  return errors;
}
