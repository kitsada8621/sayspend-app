import { createBrowserRouter } from 'react-router';
import { AppShell } from '../components/AppShell';
import { UnexpectedError } from '../components/UnexpectedError';

export const router = createBrowserRouter([
  {
    Component: AppShell,
    // The router catches errors of its routes before the root ErrorBoundary can.
    ErrorBoundary: UnexpectedError,
    HydrateFallback: () => null,
    children: [
      { path: '/', lazy: async () => ({ Component: (await import('../pages/ChatPage')).ChatPage }) },
      { path: '/expenses', lazy: async () => ({ Component: (await import('../pages/ExpensesPage')).ExpensesPage }) },
      { path: '/dashboard', lazy: async () => ({ Component: (await import('../pages/DashboardPage')).DashboardPage }) },
      { path: '/manage', lazy: async () => ({ Component: (await import('../pages/ManagePage')).ManagePage }) },
      { path: '/settings', lazy: async () => ({ Component: (await import('../pages/SettingsPage')).SettingsPage }) },
    ],
  },
]);
