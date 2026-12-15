import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import { useState, type FormEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { checkEmail, type LoginErrors } from '../utils/loginForm';

interface Props {
  titleId: string;
  title: string;
  submitLabel: string;
  mutation: {
    mutate: (email: string) => void;
    reset: () => void;
    isPending: boolean;
    error: Error | null;
    fieldErrors: Map<string, string>;
  };
  onClose: () => void;
}

/** The body of a dialog that asks for one email address. */
export function EmailForm({ titleId, title, submitLabel, mutation, onClose }: Props) {
  const { t } = useTranslation();
  const [email, setEmail] = useState('');
  const [error, setError] = useState<LoginErrors['email']>();
  const message = error ? t(`common:auth.${error}`) : mutation.fieldErrors.get('email');

  function submit(event: FormEvent) {
    event.preventDefault();
    const found = checkEmail(email);
    setError(found);
    mutation.reset();
    if (!found) mutation.mutate(email);
  }

  return (
    <form noValidate onSubmit={submit}>
      <DialogTitle id={titleId}>{title}</DialogTitle>
      <DialogContent>
        <Stack spacing={2} sx={{ pt: 1 }}>
          {mutation.error && mutation.fieldErrors.size === 0 && <Alert severity="error">{mutation.error.message}</Alert>}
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
        <Button color="inherit" disabled={mutation.isPending} onClick={onClose}>
          {t('common:users.cancel')}
        </Button>
        <Button type="submit" variant="contained" color="accent" loading={mutation.isPending}>
          {submitLabel}
        </Button>
      </DialogActions>
    </form>
  );
}
