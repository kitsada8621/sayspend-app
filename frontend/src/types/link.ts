export interface IssuedLink {
  link: string;
  expiresAt: string;
  emailSent: boolean;
}

export type PasswordResetMethod = 'temporaryPassword' | 'link';

export type PasswordReset =
  | { method: 'temporaryPassword'; temporaryPassword: string }
  | ({ method: 'link' } & IssuedLink);

export interface LinkInfo {
  purpose: 'invitation' | 'passwordReset';
  email: string;
  expiresAt: string;
}
