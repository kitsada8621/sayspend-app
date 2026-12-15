import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import FormControlLabel from '@mui/material/FormControlLabel';
import Radio from '@mui/material/Radio';
import RadioGroup from '@mui/material/RadioGroup';
import Typography from '@mui/material/Typography';
import { useId, useState, type FormEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { useResetPassword } from '../hooks/useUsers';
import type { User } from '../types/auth';
import type { PasswordResetMethod } from '../types/link';
import { IssuedLinkView } from './IssuedLinkView';
import { TemporaryPassword } from './TemporaryPassword';

const METHODS = [
  { value: 'link', label: 'common:users.byLink', hint: 'common:users.byLinkHint' },
  { value: 'temporaryPassword', label: 'common:users.byTemporaryPassword', hint: 'common:users.byTemporaryPasswordHint' },
] as const;

interface Props {
  open: boolean;
  // Kept after closing, so that the text stays during the closing animation.
  user: User | null;
  onClose: () => void;
}

export function ResetPasswordDialog({ open, user, onClose }: Props) {
  const { t } = useTranslation();
  const titleId = useId();
  const reset = useResetPassword();
  const [method, setMethod] = useState<PasswordResetMethod>('link');

  function submit(event: FormEvent) {
    event.preventDefault();
    if (user) reset.mutate({ id: user.id, method });
  }

  function content() {
    if (reset.data?.method === 'link') {
      return <IssuedLinkView titleId={titleId} title={t('common:users.linkTitle')} issued={reset.data} onClose={onClose} />;
    }
    if (reset.data) {
      return (
        <TemporaryPassword
          titleId={titleId}
          title={t('common:users.temporaryTitle')}
          password={reset.data.temporaryPassword}
          onClose={onClose}
        />
      );
    }
    return (
      <form onSubmit={submit}>
        <DialogTitle id={titleId}>{t('common:users.resetTitle')}</DialogTitle>
        <DialogContent>
          {reset.error && (
            <Alert severity="error" sx={{ mb: 2 }}>
              {reset.error.message}
            </Alert>
          )}
          <DialogContentText sx={{ overflowWrap: 'anywhere', mb: 2 }}>
            {t('common:users.resetFor', { email: user?.email })}
          </DialogContentText>
          <RadioGroup
            aria-labelledby={titleId}
            value={method}
            onChange={(event) => setMethod(event.target.value as PasswordResetMethod)}
          >
            {METHODS.map(({ value, label, hint }) => (
              <div key={value}>
                <FormControlLabel value={value} control={<Radio />} label={t(label)} />
                <Typography variant="body2" color="text.secondary" sx={{ pl: 4, pb: 1 }}>
                  {t(hint)}
                </Typography>
              </div>
            ))}
          </RadioGroup>
        </DialogContent>
        <DialogActions>
          <Button color="inherit" disabled={reset.isPending} onClick={onClose}>
            {t('common:users.cancel')}
          </Button>
          <Button type="submit" variant="contained" color="accent" loading={reset.isPending}>
            {t('common:users.confirmReset')}
          </Button>
        </DialogActions>
      </form>
    );
  }

  return (
    <Dialog
      open={open}
      // Stays open while saving, and while the outcome is shown: it cannot be asked for again.
      onClose={() => !reset.isPending && !reset.data && onClose()}
      aria-labelledby={titleId}
      fullWidth
      maxWidth="xs"
      slotProps={{
        transition: {
          onExited: () => {
            reset.reset();
            setMethod('link');
          },
        },
      }}
    >
      {content()}
    </Dialog>
  );
}
