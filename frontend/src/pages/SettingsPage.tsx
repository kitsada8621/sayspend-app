import Alert from '@mui/material/Alert';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import CircularProgress from '@mui/material/CircularProgress';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import { useEffect, useId, useRef, type ReactNode, type Ref } from 'react';
import { useTranslation } from 'react-i18next';
import { useLocation } from 'react-router';
import { ChangePasswordForm } from '../components/ChangePasswordForm';
import { ConsentCard } from '../components/ConsentCard';
import { DisplaySettings } from '../components/DisplaySettings';
import { LlmSettingsForm } from '../components/LlmSettingsForm';
import { useConsent, useLlmSettings } from '../hooks/useLlm';

function Section({ title, children, ref }: { title: string; children: ReactNode; ref?: Ref<HTMLDivElement> }) {
  const titleId = useId();
  return (
    // Focusable by script only, for a link that leads to the section.
    <Card component="section" aria-labelledby={titleId} ref={ref} tabIndex={ref ? -1 : undefined} sx={{ '&:focus': { outline: 'none' } }}>
      <CardContent>
        <Stack spacing={2}>
          <Typography id={titleId} variant="h6" component="h2">
            {title}
          </Typography>
          {children}
        </Stack>
      </CardContent>
    </Card>
  );
}

export function SettingsPage() {
  const { t } = useTranslation();
  const consent = useConsent();
  const settings = useLlmSettings();
  const error = consent.error ?? settings.error;
  // The form starts from the settings once, so it must not start from a cached copy.
  const loaded = !!consent.data && settings.data !== undefined && settings.isFetchedAfterMount;
  const account = useRef<HTMLDivElement>(null);
  const { hash, key } = useLocation();
  // Not before the sections above have their height. Focusing scrolls to the section.
  const settled = loaded || !!error;
  useEffect(() => {
    if (settled && hash === '#account') account.current?.focus();
  }, [settled, hash, key]);

  return (
    <Stack spacing={2} sx={{ maxWidth: 'sm' }}>
      {error && <Alert severity="error">{error.message}</Alert>}
      {loaded && consent.data && settings.data !== undefined ? (
        <>
          <Section title={t('common:consent.title')}>
            <ConsentCard consent={consent.data} />
          </Section>
          <Section title={t('common:llm.title')}>
            <LlmSettingsForm saved={settings.data} consented={consent.data.accepted} />
          </Section>
        </>
      ) : (
        !error && <CircularProgress aria-label={t('common:loading')} />
      )}
      <Section title={t('common:account.title')} ref={account}>
        <ChangePasswordForm />
      </Section>
      <Section title={t('common:display.title')}>
        <DisplaySettings />
      </Section>
    </Stack>
  );
}
