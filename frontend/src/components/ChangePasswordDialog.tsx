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
import { useChangePassword } from '../hooks/useAuthActions';
import { checkPasswordForm, type PasswordErrors, type PasswordForm } from '../utils/passwordForm';

const FIELDS = [
  { name: 'currentPassword', label: 'common:password.current', autoComplete: 'current-password' },
  { name: 'newPassword', label: 'common:password.new', autoComplete: 'new-password' },
  { name: 'confirmPassword', label: 'common:password.confirm', autoComplete: 'new-password' },
] as const;

const EMPTY: PasswordForm = { currentPassword: '', newPassword: '', confirmPassword: '' };

interface Props {
  open: boolean;
  onClose: () => void;
  onChanged: () => void;
}

export function ChangePasswordDialog({ open, onClose, onChanged }: Props) {
  const titleId = useId();
  const change = useChangePassword(onChanged);

  return (
    <Dialog
      open={open}
      // Stays open while saving, so that a failure is not missed.
      onClose={() => !change.isPending && onClose()}
      aria-labelledby={titleId}
      fullWidth
      maxWidth="xs"
      slotProps={{ transition: { onExited: () => change.reset() } }}
    >
      {/* The dialog unmounts its content when closed, which forgets what was typed. */}
      <Form titleId={titleId} change={change} onClose={onClose} />
    </Dialog>
  );
}

interface FormProps {
  titleId: string;
  change: ReturnType<typeof useChangePassword>;
  onClose: () => void;
}

function Form({ titleId, change, onClose }: FormProps) {
  const { t } = useTranslation();
  const [values, setValues] = useState(EMPTY);
  const [errors, setErrors] = useState<PasswordErrors>({});

  function submit(event: FormEvent) {
    event.preventDefault();
    const found = checkPasswordForm(values);
    setErrors(found);
    change.reset();
    const { currentPassword, newPassword } = values;
    if (Object.keys(found).length === 0) change.mutate({ currentPassword, newPassword });
  }

  return (
    <form noValidate onSubmit={submit}>
      <DialogTitle id={titleId}>{t('common:password.title')}</DialogTitle>
      <DialogContent>
        <Stack spacing={2} sx={{ pt: 1 }}>
          {change.error && change.fieldErrors.size === 0 && <Alert severity="error">{change.error.message}</Alert>}
          {FIELDS.map(({ name, label, autoComplete }) => {
            const found = errors[name];
            const message = found ? t(`common:password.error.${found}`) : change.fieldErrors.get(name);
            return (
              <TextField
                key={name}
                type="password"
                label={t(label)}
                autoComplete={autoComplete}
                value={values[name]}
                onChange={(event) => setValues({ ...values, [name]: event.target.value })}
                error={Boolean(message)}
                helperText={message}
              />
            );
          })}
        </Stack>
      </DialogContent>
      <DialogActions>
        <Button color="inherit" disabled={change.isPending} onClick={onClose}>
          {t('common:password.cancel')}
        </Button>
        <Button type="submit" variant="contained" color="accent" loading={change.isPending}>
          {t('common:password.save')}
        </Button>
      </DialogActions>
    </form>
  );
}
