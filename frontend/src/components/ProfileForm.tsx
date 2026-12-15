import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import { useState, type FormEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { useUpdateDisplayName } from '../hooks/useAuthActions';
import { checkDisplayName, type DisplayNameError } from '../utils/profileForm';

export function ProfileForm({ displayName }: { displayName: string }) {
  const { t } = useTranslation();
  const [value, setValue] = useState(displayName);
  const [error, setError] = useState<DisplayNameError | null>(null);
  const update = useUpdateDisplayName();

  function submit(event: FormEvent) {
    event.preventDefault();
    const found = checkDisplayName(value);
    setError(found);
    update.reset();
    if (!found) update.mutate(value);
  }

  const message = error ? t(`common:profile.error.${error}`) : update.fieldErrors.get('displayName');
  return (
    <form noValidate onSubmit={submit}>
      <Stack spacing={2}>
        {update.isSuccess && <Alert severity="success">{t('common:profile.saved')}</Alert>}
        {update.error && update.fieldErrors.size === 0 && <Alert severity="error">{update.error.message}</Alert>}
        <TextField
          label={t('common:profile.displayName')}
          autoComplete="nickname"
          value={value}
          onChange={(event) => setValue(event.target.value)}
          error={Boolean(message)}
          helperText={message ?? t('common:profile.hint')}
        />
        <Button type="submit" variant="contained" color="accent" loading={update.isPending} sx={{ alignSelf: 'flex-start' }}>
          {t('common:profile.save')}
        </Button>
      </Stack>
    </form>
  );
}
