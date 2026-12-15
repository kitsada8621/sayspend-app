export interface User {
  id: string;
  email: string;
  role: 'user' | 'admin';
  status: 'invited' | 'active' | 'deactivated';
  /** Omitted by the server when the User has set none. */
  displayName?: string;
  createdAt: string;
}

export interface AuthToken {
  accessToken: string;
  expiresIn: number;
  user: User;
}

export interface ChangePasswordRequest {
  currentPassword: string;
  newPassword: string;
}

export interface LoginRequest {
  email: string;
  password: string;
}
