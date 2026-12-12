import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import { useState, type FormEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { Navigate, useLocation } from 'react-router';
import { PreferenceMenus } from '../components/PreferenceMenus';
import { SessionLoading } from '../components/SessionLoading';
import { useLogin } from '../hooks/useAuthActions';
import { useSession } from '../hooks/useSession';
import { checkLogin, type LoginErrors } from '../utils/loginForm';

export function LoginPage() {
  const { t } = useTranslation();
  const session = useSession();
  const location = useLocation();
  const login = useLogin();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [errors, setErrors] = useState<LoginErrors>({});

  if (session.status === 'loading') return <SessionLoading />;
  if (session.status === 'authenticated') {
    const from = (location.state as { from?: string } | null)?.from;
    return <Navigate to={from ?? '/'} replace />;
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    const found = checkLogin(email, password);
    setErrors(found);
    login.reset();
    if (!found.email && !found.password) login.mutate({ email: email.trim(), password });
  }

  const emailError = errors.email ? t(`common:auth.${errors.email}`) : login.fieldErrors.get('email');
  const passwordError = errors.password ? t(`common:auth.${errors.password}`) : login.fieldErrors.get('password');

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', minHeight: '100dvh', p: 2 }}>
      <Box sx={{ display: 'flex', justifyContent: 'flex-end' }}>
        <PreferenceMenus />
      </Box>
      <Box component="main" sx={{ flexGrow: 1, display: 'grid', placeItems: 'center' }}>
        <Card variant="outlined" sx={{ width: '100%', maxWidth: 400 }}>
          <CardContent>
            <Stack component="form" noValidate onSubmit={submit} spacing={2}>
              <Typography variant="h4" component="h1" sx={{ textAlign: 'center' }}>
                {t('common:app.name')}
              </Typography>
              {login.error && <Alert severity="error">{login.error.message}</Alert>}
              <TextField
                type="email"
                label={t('common:auth.email')}
                autoComplete="username"
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                error={Boolean(emailError)}
                helperText={emailError}
              />
              <TextField
                type="password"
                label={t('common:auth.password')}
                autoComplete="current-password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                error={Boolean(passwordError)}
                helperText={passwordError}
              />
              <Button type="submit" variant="contained" color="accent" size="large" loading={login.isPending}>
                {t('common:auth.submit')}
              </Button>
            </Stack>
          </CardContent>
        </Card>
      </Box>
    </Box>
  );
}
