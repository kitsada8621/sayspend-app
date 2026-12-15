import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import { useState, type FormEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { useChangePassword } from '../hooks/useAuthActions';
import { checkPasswordForm, type PasswordErrors, type PasswordForm } from '../utils/passwordForm';

const FIELDS = [
  { name: 'currentPassword', label: 'common:password.current', autoComplete: 'current-password' },
  { name: 'newPassword', label: 'common:password.new', autoComplete: 'new-password' },
  { name: 'confirmPassword', label: 'common:password.confirm', autoComplete: 'new-password' },
] as const;

const EMPTY: PasswordForm = { currentPassword: '', newPassword: '', confirmPassword: '' };

export function ChangePasswordForm() {
  const { t } = useTranslation();
  const [values, setValues] = useState(EMPTY);
  const [errors, setErrors] = useState<PasswordErrors>({});
  const change = useChangePassword(() => setValues(EMPTY));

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
      <Stack spacing={2}>
        <Typography sx={{ fontSize: 14, color: 'text.secondary' }}>{t('common:password.title')}</Typography>
        {change.isSuccess && <Alert severity="success">{t('common:password.changed')}</Alert>}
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
        <Button type="submit" variant="contained" color="accent" loading={change.isPending} sx={{ alignSelf: 'flex-start' }}>
          {t('common:password.save')}
        </Button>
      </Stack>
    </form>
  );
}
