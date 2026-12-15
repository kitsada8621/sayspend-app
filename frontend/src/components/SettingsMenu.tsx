import List from '@mui/material/List';
import ListItem from '@mui/material/ListItem';
import ListItemButton from '@mui/material/ListItemButton';
import ListItemIcon from '@mui/material/ListItemIcon';
import ListItemText from '@mui/material/ListItemText';
import { ChevronRight, KeyRound, Palette, Sparkles, User } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { NavLink } from 'react-router';
import { SETTINGS_PAGES } from '../utils/settingsPages';

const ICONS = {
  '/settings/profile': User,
  '/settings/password': KeyRound,
  '/settings/assistant': Sparkles,
  '/settings/display': Palette,
} as const;

/** The sub-pages of Settings: the menu beside the content on a desktop, the list on a phone. */
export function SettingsMenu({ showChevron }: { showChevron: boolean }) {
  const { t } = useTranslation();

  return (
    <nav aria-label={t('common:settings.menu')}>
      <List disablePadding sx={{ display: 'flex', flexDirection: 'column', gap: 0.5 }}>
        {SETTINGS_PAGES.map(({ to, label }) => {
          const Icon = ICONS[to];
          return (
            <ListItem key={to} disablePadding>
              {/* NavLink marks the current sub-page with aria-current. */}
              <ListItemButton component={NavLink} to={to} sx={{ gap: 1.25, px: 1.5 }}>
                <ListItemIcon sx={{ minWidth: 0, color: 'inherit' }}>
                  <Icon size={16} />
                </ListItemIcon>
                <ListItemText primary={t(label)} />
                {showChevron && <ChevronRight size={16} aria-hidden />}
              </ListItemButton>
            </ListItem>
          );
        })}
      </List>
    </nav>
  );
}
