import Alert from '@mui/material/Alert';
import CircularProgress from '@mui/material/CircularProgress';
import Stack from '@mui/material/Stack';
import { useTranslation } from 'react-i18next';
import { ConsentCard, ConsentStatus } from '../components/ConsentCard';
import { LlmSettingsForm } from '../components/LlmSettingsForm';
import { SettingsSection } from '../components/SettingsSection';
import { useConsent, useLlmSettings } from '../hooks/useLlm';

export function AssistantSettingsPage() {
  const { t } = useTranslation();
  const consent = useConsent();
  const settings = useLlmSettings();
  const error = consent.error ?? settings.error;
  // The form starts from the settings once, so it must not start from a cached copy.
  const loaded = !!consent.data && settings.data !== undefined && settings.isFetchedAfterMount;

  return (
    <Stack spacing={2}>
      {error && <Alert severity="error">{error.message}</Alert>}
      {loaded && consent.data && settings.data !== undefined ? (
        <>
          <SettingsSection title={t('common:consent.title')} status={<ConsentStatus accepted={consent.data.accepted} />}>
            <ConsentCard consent={consent.data} />
          </SettingsSection>
          <SettingsSection title={t('common:llm.title')}>
            <LlmSettingsForm saved={settings.data} consented={consent.data.accepted} />
          </SettingsSection>
        </>
      ) : (
        !error && <CircularProgress aria-label={t('common:loading')} />
      )}
    </Stack>
  );
}
