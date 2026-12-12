import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import { useId, useState, type FormEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { useCreateUser } from '../hooks/useUsers';
import { checkEmail, type LoginErrors } from '../utils/loginForm';

interface Props {
  open: boolean;
  onClose: () => void;
}

export function CreateUserDialog({ open, onClose }: Props) {
  const titleId = useId();
  const create = useCreateUser();

  return (
    <Dialog
      open={open}
      // Stays open while saving, and while the password is shown: it cannot be asked for again.
      onClose={() => !create.isPending && !create.data && onClose()}
      aria-labelledby={titleId}
      fullWidth
      maxWidth="xs"
      slotProps={{ transition: { onExited: () => create.reset() } }}
    >
      {create.data ? (
        <Password titleId={titleId} password={create.data.temporaryPassword} onClose={onClose} />
      ) : (
        <Form titleId={titleId} create={create} onClose={onClose} />
      )}
    </Dialog>
  );
}

interface FormProps {
  titleId: string;
  create: ReturnType<typeof useCreateUser>;
  onClose: () => void;
}

function Form({ titleId, create, onClose }: FormProps) {
  const { t } = useTranslation();
  const [email, setEmail] = useState('');
  const [error, setError] = useState<LoginErrors['email']>();
  const message = error ? t(`common:auth.${error}`) : create.fieldErrors.get('email');

  function submit(event: FormEvent) {
    event.preventDefault();
    const found = checkEmail(email);
    setError(found);
    create.reset();
    if (!found) create.mutate(email);
  }

  return (
    <form noValidate onSubmit={submit}>
      <DialogTitle id={titleId}>{t('common:users.create')}</DialogTitle>
      <DialogContent>
        <Stack spacing={2} sx={{ pt: 1 }}>
          {create.error && create.fieldErrors.size === 0 && <Alert severity="error">{create.error.message}</Alert>}
          <TextField
            type="email"
            label={t('common:users.email')}
            autoComplete="off"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            error={Boolean(message)}
            helperText={message}
          />
        </Stack>
      </DialogContent>
      <DialogActions>
        <Button color="inherit" disabled={create.isPending} onClick={onClose}>
          {t('common:users.cancel')}
        </Button>
        <Button type="submit" variant="contained" color="accent" loading={create.isPending}>
          {t('common:users.save')}
        </Button>
      </DialogActions>
    </form>
  );
}

function Password({ titleId, password, onClose }: { titleId: string; password: string; onClose: () => void }) {
  const { t } = useTranslation();

  return (
    <>
      <DialogTitle id={titleId}>{t('common:users.createdTitle')}</DialogTitle>
      <DialogContent>
        <Stack sx={{ pt: 1 }}>
          <TextField
            label={t('common:users.temporaryPassword')}
            value={password}
            helperText={t('common:users.temporaryPasswordHint')}
            onFocus={(event) => event.target.select()}
            slotProps={{ htmlInput: { readOnly: true } }}
          />
        </Stack>
      </DialogContent>
      <DialogActions>
        <Button variant="contained" color="accent" onClick={onClose}>
          {t('common:users.close')}
        </Button>
      </DialogActions>
    </>
  );
}
