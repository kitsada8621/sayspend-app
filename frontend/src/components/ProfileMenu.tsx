import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import ListItemIcon from '@mui/material/ListItemIcon';
import ListItemText from '@mui/material/ListItemText';
import Menu from '@mui/material/Menu';
import MenuItem from '@mui/material/MenuItem';
import Snackbar from '@mui/material/Snackbar';
import { CircleUserRound, KeyRound, LogOut } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useLogout } from '../hooks/useAuthActions';
import { useSession } from '../hooks/useSession';
import { ChangePasswordDialog } from './ChangePasswordDialog';

export function ProfileMenu() {
  const { t } = useTranslation();
  const session = useSession();
  const logout = useLogout();
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  const [changingPassword, setChangingPassword] = useState(false);
  const [passwordChanged, setPasswordChanged] = useState(false);

  if (session.status !== 'authenticated') return null;

  return (
    <>
      <Button
        fullWidth
        color="inherit"
        startIcon={<CircleUserRound />}
        aria-haspopup="menu"
        onClick={(event) => setAnchor(event.currentTarget)}
        sx={{ justifyContent: 'flex-start', textTransform: 'none', overflowWrap: 'anywhere', textAlign: 'start' }}
      >
        {session.user.email}
      </Button>
      <Menu anchorEl={anchor} open={anchor !== null} onClose={() => setAnchor(null)}>
        <MenuItem
          onClick={() => {
            setAnchor(null);
            setChangingPassword(true);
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
        >
          <ListItemIcon>
            <LogOut />
          </ListItemIcon>
          <ListItemText primary={t('common:auth.logout')} />
        </MenuItem>
      </Menu>
      <ChangePasswordDialog
        open={changingPassword}
        onClose={() => setChangingPassword(false)}
        onChanged={() => {
          setChangingPassword(false);
          setPasswordChanged(true);
        }}
      />
      <Snackbar open={passwordChanged} autoHideDuration={6000} onClose={() => setPasswordChanged(false)}>
        <Alert severity="success" onClose={() => setPasswordChanged(false)}>
          {t('common:password.changed')}
        </Alert>
      </Snackbar>
      <Snackbar open={logout.isError} autoHideDuration={6000} onClose={() => logout.reset()}>
        <Alert severity="error" onClose={() => logout.reset()}>
          {logout.error?.message}
        </Alert>
      </Snackbar>
    </>
  );
}
