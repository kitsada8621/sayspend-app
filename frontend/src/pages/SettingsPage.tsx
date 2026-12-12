import Alert from '@mui/material/Alert';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import CircularProgress from '@mui/material/CircularProgress';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import { useId, type ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { ConsentCard } from '../components/ConsentCard';
import { DisplaySettings } from '../components/DisplaySettings';
import { LlmSettingsForm } from '../components/LlmSettingsForm';
import { PageTitle } from '../components/PageTitle';
import { useConsent, useLlmSettings } from '../hooks/useLlm';

function Section({ title, children }: { title: string; children: ReactNode }) {
  const titleId = useId();
  return (
    <Card component="section" variant="outlined" aria-labelledby={titleId}>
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

  return (
    <Stack spacing={2} sx={{ maxWidth: 'sm' }}>
      <PageTitle title={t('common:nav.settings')} />
      {error && <Alert severity="error">{error.message}</Alert>}
      {/* The form starts from the settings once, so it must not start from a cached copy. */}
      {consent.data && settings.data !== undefined && settings.isFetchedAfterMount ? (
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
      <Section title={t('common:display.title')}>
        <DisplaySettings />
      </Section>
    </Stack>
  );
}
