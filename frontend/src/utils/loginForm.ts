export interface LoginErrors {
  email?: 'required' | 'invalidEmail';
  password?: 'required';
}

// Catches typos only: the server decides what a valid address is.
const EMAIL_SHAPE = /^[^\s@]+@[^\s@]+$/;

export function checkLogin(email: string, password: string): LoginErrors {
  const errors: LoginErrors = {};
  if (!email.trim()) errors.email = 'required';
  else if (!EMAIL_SHAPE.test(email.trim())) errors.email = 'invalidEmail';
  if (!password) errors.password = 'required';
  return errors;
}
