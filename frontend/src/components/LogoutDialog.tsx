import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';

interface Props {
  open: boolean;
  pending: boolean;
  onConfirm: () => void;
  onClose: () => void;
}

export function LogoutDialog({ open, pending, onConfirm, onClose }: Props) {
  const { t } = useTranslation();
  const titleId = useId();

  return (
    <Dialog open={open} onClose={() => !pending && onClose()} aria-labelledby={titleId} fullWidth maxWidth="xs">
      <DialogTitle id={titleId}>{t('common:auth.logoutTitle')}</DialogTitle>
      <DialogContent>
        <DialogContentText>{t('common:auth.logoutWarning')}</DialogContentText>
      </DialogContent>
      <DialogActions>
        <Button color="inherit" disabled={pending} onClick={onClose}>
          {t('common:expense.cancel')}
        </Button>
        <Button variant="contained" color="error" loading={pending} onClick={onConfirm}>
          {t('common:auth.logout')}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
