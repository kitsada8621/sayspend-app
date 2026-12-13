import Alert from '@mui/material/Alert';
import Avatar from '@mui/material/Avatar';
import Box from '@mui/material/Box';
import IconButton from '@mui/material/IconButton';
import ListItemIcon from '@mui/material/ListItemIcon';
import ListItemText from '@mui/material/ListItemText';
import Menu from '@mui/material/Menu';
import MenuItem from '@mui/material/MenuItem';
import Snackbar from '@mui/material/Snackbar';
import Typography from '@mui/material/Typography';
import { Ellipsis, KeyRound, LogOut } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Link } from 'react-router';
import { useLogout } from '../hooks/useAuthActions';
import { useSession } from '../hooks/useSession';

export function AccountRow({ onNavigate }: { onNavigate: () => void }) {
  const { t } = useTranslation();
  const session = useSession();
  const logout = useLogout();
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);

  if (session.status !== 'authenticated') return null;
  const { email } = session.user;

  return (
    <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.125, mt: 0.875, pt: 1.375, px: 0.875, borderTop: 1, borderColor: 'divider' }}>
      <Avatar
        aria-hidden
        sx={{ width: 33, height: 33, fontSize: 12, fontWeight: 700, bgcolor: 'secondary.main', color: 'secondary.contrastText' }}
      >
        {email.charAt(0).toUpperCase()}
      </Avatar>
      <Typography noWrap title={email} sx={{ flexGrow: 1, minWidth: 0, fontSize: 11, fontWeight: 600 }}>
        {email}
      </Typography>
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
          paper: { sx: { width: 205, p: 0.875, '& .MuiListItemText-primary': { fontSize: 12 }, '& .lucide': { width: 16, height: 16 } } },
          list: { disablePadding: true },
        }}
      >
        <MenuItem
          component={Link}
          to="/settings#account"
          onClick={() => {
            setAnchor(null);
            onNavigate();
          }}
        >
          <ListItemIcon>
            <KeyRound />
          </ListItemIcon>
          <ListItemText primary={t('common:password.title')} />
        </MenuItem>
        <MenuItem
          disabled={logout.isPending}
          onClick={() => {
            setAnchor(null);
            logout.mutate();
          }}
          sx={{ color: 'error.main' }}
        >
          <ListItemIcon sx={{ color: 'inherit' }}>
            <LogOut />
          </ListItemIcon>
          <ListItemText primary={t('common:auth.logout')} />
        </MenuItem>
      </Menu>
      <Snackbar open={logout.isError} autoHideDuration={6000} onClose={() => logout.reset()}>
        <Alert severity="error" onClose={() => logout.reset()}>
          {logout.error?.message}
        </Alert>
      </Snackbar>
    </Box>
  );
}
