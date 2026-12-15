export interface LoginErrors {
  email?: 'required' | 'invalidEmail';
  password?: 'required';
}

// Catches typos only: the server decides what a valid address is.
const EMAIL_SHAPE = /^[^\s@]+@[^\s@]+$/;

export function checkEmail(email: string): LoginErrors['email'] {
  if (!email.trim()) return 'required';
  if (!EMAIL_SHAPE.test(email.trim())) return 'invalidEmail';
  return undefined;
}

export function checkLogin(email: string, password: string): LoginErrors {
  const errors: LoginErrors = {};
  const emailError = checkEmail(email);
  if (emailError) errors.email = emailError;
  if (!password) errors.password = 'required';
  return errors;
}
