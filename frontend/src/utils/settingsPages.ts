/** The sub-pages of Settings, in the order of the menu. */
export const SETTINGS_PAGES = [
  { to: '/settings/profile', label: 'common:settings.profile' },
  { to: '/settings/password', label: 'common:settings.password' },
  { to: '/settings/assistant', label: 'common:settings.assistant' },
  { to: '/settings/display', label: 'common:settings.display' },
] as const;
