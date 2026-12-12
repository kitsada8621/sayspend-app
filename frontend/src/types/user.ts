import type { User } from './auth';

export interface UserPage {
  users: User[];
  totalItems: number;
}

export interface CreatedUser {
  user: User;
  temporaryPassword: string;
}

export type SettableStatus = 'active' | 'deactivated';
