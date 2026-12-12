import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { useRemoveUser } from '../hooks/useUsers';
import type { User } from '../types/auth';

interface Props {
  open: boolean;
  // Kept after closing, so that the text stays during the closing animation.
  user: User | null;
  onClose: () => void;
}

export function DeleteUserDialog({ open, user, onClose }: Props) {
  const { t } = useTranslation();
  const titleId = useId();
  const remove = useRemoveUser();

  return (
    <Dialog
      open={open}
      onClose={() => !remove.isPending && onClose()}
      aria-labelledby={titleId}
      fullWidth
      maxWidth="xs"
      slotProps={{ transition: { onExited: () => remove.reset() } }}
    >
      <DialogTitle id={titleId}>{t('common:users.removeTitle')}</DialogTitle>
      <DialogContent>
        {remove.error && (
          <Alert severity="error" sx={{ mb: 2 }}>
            {remove.error.message}
          </Alert>
        )}
        <DialogContentText sx={{ overflowWrap: 'anywhere' }}>
          {t('common:users.removeWarning', { email: user?.email, interpolation: { escapeValue: false } })}
        </DialogContentText>
      </DialogContent>
      <DialogActions>
        <Button color="inherit" disabled={remove.isPending} onClick={onClose}>
          {t('common:users.cancel')}
        </Button>
        <Button
          variant="contained"
          color="error"
          loading={remove.isPending}
          onClick={() => user && remove.mutate(user.id, { onSuccess: onClose })}
        >
          {t('common:users.confirmRemove')}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
