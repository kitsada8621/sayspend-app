import { createBrowserRouter } from 'react-router';
import { AppShell } from '../components/AppShell';
import { UnexpectedError } from '../components/UnexpectedError';
import { RequireAdmin } from './RequireAdmin';
import { RequireAuth } from './RequireAuth';

export const router = createBrowserRouter([
  {
    // The router catches errors of its routes before the root ErrorBoundary can.
    ErrorBoundary: UnexpectedError,
    HydrateFallback: () => null,
    children: [
      { path: '/login', lazy: async () => ({ Component: (await import('../pages/LoginPage')).LoginPage }) },
      // Public: the one-time token is all that the holder of a link has.
      { path: '/set-password', lazy: async () => ({ Component: (await import('../pages/SetPasswordPage')).SetPasswordPage }) },
      {
        Component: RequireAuth,
        children: [
          {
            Component: AppShell,
            children: [
              { path: '/', lazy: async () => ({ Component: (await import('../pages/ChatPage')).ChatPage }) },
              { path: '/chat/:conversationId', lazy: async () => ({ Component: (await import('../pages/ChatPage')).ChatPage }) },
              { path: '/expenses', lazy: async () => ({ Component: (await import('../pages/ExpensesPage')).ExpensesPage }) },
              { path: '/dashboard', lazy: async () => ({ Component: (await import('../pages/DashboardPage')).DashboardPage }) },
              { path: '/manage', lazy: async () => ({ Component: (await import('../pages/ManagePage')).ManagePage }) },
              {
                path: '/settings',
                lazy: async () => ({ Component: (await import('../pages/SettingsLayout')).SettingsLayout }),
                children: [
                  { path: 'profile', lazy: async () => ({ Component: (await import('../pages/ProfileSettingsPage')).ProfileSettingsPage }) },
                  { path: 'password', lazy: async () => ({ Component: (await import('../pages/PasswordSettingsPage')).PasswordSettingsPage }) },
                  { path: 'assistant', lazy: async () => ({ Component: (await import('../pages/AssistantSettingsPage')).AssistantSettingsPage }) },
                  { path: 'display', lazy: async () => ({ Component: (await import('../pages/DisplaySettingsPage')).DisplaySettingsPage }) },
                ],
              },
              {
                Component: RequireAdmin,
                children: [
                  { path: '/admin/users', lazy: async () => ({ Component: (await import('../pages/AdminUsersPage')).AdminUsersPage }) },
                ],
              },
            ],
          },
        ],
      },
    ],
  },
]);
