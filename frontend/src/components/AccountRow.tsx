import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import IconButton from '@mui/material/IconButton';
import ListItemIcon from '@mui/material/ListItemIcon';
import ListItemText from '@mui/material/ListItemText';
import Menu from '@mui/material/Menu';
import MenuItem from '@mui/material/MenuItem';
import Snackbar from '@mui/material/Snackbar';
import Typography from '@mui/material/Typography';
import { Ellipsis, KeyRound, LogOut, User } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Link } from 'react-router';
import { useLogout } from '../hooks/useAuthActions';
import { useSession } from '../hooks/useSession';
import { LogoutDialog } from './LogoutDialog';
import { UserAvatar } from './UserAvatar';

export function AccountRow({ onNavigate }: { onNavigate: () => void }) {
  const { t } = useTranslation();
  const session = useSession();
  const logout = useLogout();
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  const [confirming, setConfirming] = useState(false);

  if (session.status !== 'authenticated') return null;
  const { user } = session;

  return (
    <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.125, mt: 0.875, pt: 1.375, px: 0.875, borderTop: 1, borderColor: 'divider' }}>
      <UserAvatar user={user} size={33} />
      <Box sx={{ flexGrow: 1, minWidth: 0 }}>
        {user.displayName && (
          <Typography noWrap title={user.displayName} sx={{ fontSize: 14, fontWeight: 600 }}>
            {user.displayName}
          </Typography>
        )}
        <Typography
          noWrap
          title={user.email}
          sx={user.displayName ? { fontSize: 12, color: 'text.secondary' } : { fontSize: 14, fontWeight: 600 }}
        >
          {user.email}
        </Typography>
      </Box>
      <IconButton
        aria-label={t('common:account.menu')}
        aria-haspopup="menu"
        aria-expanded={anchor !== null}
        onClick={(event) => setAnchor(event.currentTarget)}
        sx={{ color: 'text.secondary' }}
      >
        <Ellipsis />
      </IconButton>
      <Menu
        anchorEl={anchor}
        open={anchor !== null}
        onClose={() => setAnchor(null)}
        anchorOrigin={{ vertical: 'top', horizontal: 'right' }}
        transformOrigin={{ vertical: 'bottom', horizontal: 'right' }}
        // The mockup's menu is in smaller type than the pages.
        slotProps={{
          paper: { sx: { width: 205, p: 0.875, '& .MuiListItemText-primary': { fontSize: 14 }, '& .lucide': { width: 16, height: 16 } } },
          list: { disablePadding: true },
        }}
      >
        {[
          { to: '/settings/profile', label: 'common:settings.profile', Icon: User },
          { to: '/settings/password', label: 'common:password.title', Icon: KeyRound },
        ].map(({ to, label, Icon }) => (
          <MenuItem
            key={to}
            component={Link}
            to={to}
            onClick={() => {
              setAnchor(null);
              onNavigate();
            }}
          >
            <ListItemIcon>
              <Icon />
            </ListItemIcon>
            <ListItemText primary={t(label)} />
          </MenuItem>
        ))}
        <MenuItem
          disabled={logout.isPending}
          onClick={() => {
            setAnchor(null);
            setConfirming(true);
          }}
          sx={{ color: 'error.main' }}
        >
          <ListItemIcon sx={{ color: 'inherit' }}>
            <LogOut />
          </ListItemIcon>
          <ListItemText primary={t('common:auth.logout')} />
        </MenuItem>
      </Menu>
      <LogoutDialog
        open={confirming}
        pending={logout.isPending}
        onConfirm={() => logout.mutate(undefined, { onError: () => setConfirming(false) })}
        onClose={() => setConfirming(false)}
      />
      <Snackbar open={logout.isError} autoHideDuration={6000} onClose={() => logout.reset()}>
        <Alert severity="error" onClose={() => logout.reset()}>
          {logout.error?.message}
        </Alert>
      </Snackbar>
    </Box>
  );
}
