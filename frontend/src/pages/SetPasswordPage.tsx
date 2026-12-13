import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import LinearProgress from '@mui/material/LinearProgress';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import { useState, type FormEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { Link, useLocation } from 'react-router';
import { AuthLayout } from '../components/AuthLayout';
import { DetailList, DetailRow } from '../components/DetailList';
import { useLink } from '../hooks/useLink';
import { checkNewPassword, type PasswordErrors } from '../utils/passwordForm';

/** Where an Invitation or a Reset Link leads. Its token is the fragment of the address. */
export function SetPasswordPage() {
  const token = useLocation().hash.slice(1);

  return (
    <AuthLayout>
      {/* Another link starts over, with nothing left from the one before. */}
      <SetPassword key={token} token={token} />
    </AuthLayout>
  );
}

function SetPassword({ token }: { token: string }) {
  const { t, i18n } = useTranslation();
  const { info, accept, dead } = useLink(token, i18n.language);

  if (accept.isSuccess) {
    return (
      <>
        <Alert severity="success">{t('common:setPassword.done')}</Alert>
        <LoginButton />
      </>
    );
  }
  if (!token || dead) {
    return (
      <>
        <Title text={t('common:setPassword.deadTitle')} />
        <Alert severity="error">{dead ? dead.message : t('common:setPassword.missing')}</Alert>
        <LoginButton />
      </>
    );
  }
  if (info.data) {
    return (
      <>
        <Title
          text={t(info.data.purpose === 'invitation' ? 'common:setPassword.invitationTitle' : 'common:setPassword.resetTitle')}
        />
        <PasswordForm token={token} email={info.data.email} accept={accept} />
      </>
    );
  }
  if (info.error) {
    return (
      <>
        <Alert severity="error">{info.error.message}</Alert>
        <Button variant="contained" color="accent" loading={info.isFetching} onClick={() => void info.refetch()}>
          {t('common:setPassword.retry')}
        </Button>
      </>
    );
  }
  return <LinearProgress aria-label={t('common:loading')} />;
}

function Title({ text }: { text: string }) {
  return (
    <Typography variant="h5" component="h1" sx={{ textAlign: 'center' }}>
      {text}
    </Typography>
  );
}

function LoginButton() {
  const { t } = useTranslation();

  return (
    <Button component={Link} to="/login" variant="contained" color="accent">
      {t('common:setPassword.login')}
    </Button>
  );
}

interface FormProps {
  token: string;
  email: string;
  accept: ReturnType<typeof useLink>['accept'];
}

function PasswordForm({ token, email, accept }: FormProps) {
  const { t } = useTranslation();
  const [password, setPassword] = useState('');
  const [confirm, setConfirm] = useState('');
  const [errors, setErrors] = useState<PasswordErrors>({});

  function submit(event: FormEvent) {
    event.preventDefault();
    const found = checkNewPassword(password, confirm);
    setErrors(found);
    accept.reset();
    if (!found.newPassword && !found.confirmPassword) accept.mutate({ token, password });
  }

  const passwordError = errors.newPassword
    ? t(`common:password.error.${errors.newPassword}`)
    : accept.fieldErrors.get('password');
  const confirmError = errors.confirmPassword && t(`common:password.error.${errors.confirmPassword}`);

  return (
    <Stack component="form" noValidate onSubmit={submit} spacing={2}>
      <DetailList fontSize={13}>
        <DetailRow label={t('common:setPassword.account')}>
          {/* Only the address may break inside a word, or the label would break too. */}
          <Box component="span" sx={{ overflowWrap: 'anywhere' }}>
            {email}
          </Box>
        </DetailRow>
      </DetailList>
      {/* Tells password managers which account the new password belongs to. */}
      <input type="email" autoComplete="username" value={email} readOnly hidden />
      {accept.error && accept.fieldErrors.size === 0 && <Alert severity="error">{accept.error.message}</Alert>}
      <TextField
        type="password"
        label={t('common:password.new')}
        autoComplete="new-password"
        value={password}
        onChange={(event) => setPassword(event.target.value)}
        error={Boolean(passwordError)}
        helperText={passwordError}
      />
      <TextField
        type="password"
        label={t('common:password.confirm')}
        autoComplete="new-password"
        value={confirm}
        onChange={(event) => setConfirm(event.target.value)}
        error={Boolean(confirmError)}
        helperText={confirmError}
      />
      <Button type="submit" variant="contained" color="accent" size="large" loading={accept.isPending}>
        {t('common:password.save')}
      </Button>
    </Stack>
  );
}
