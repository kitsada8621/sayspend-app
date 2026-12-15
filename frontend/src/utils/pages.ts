/** The pages of the main menu, which the topbar names too. */
export const PAGES = [
  { to: '/', label: 'common:nav.chat' },
  { to: '/expenses', label: 'common:nav.expenses' },
  { to: '/dashboard', label: 'common:nav.dashboard' },
  { to: '/manage', label: 'common:nav.manage' },
  { to: '/settings', label: 'common:nav.settings' },
] as const;

export const ADMIN_PAGES = [{ to: '/admin/users', label: 'common:nav.users' }] as const;
