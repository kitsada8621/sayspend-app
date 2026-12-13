import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import CircularProgress from '@mui/material/CircularProgress';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import { useEffect, useId, useRef, type ReactNode, type Ref } from 'react';
import { useTranslation } from 'react-i18next';
import { useLocation } from 'react-router';
import { ChangePasswordForm } from '../components/ChangePasswordForm';
import { ConsentCard, ConsentStatus } from '../components/ConsentCard';
import { DisplaySettings } from '../components/DisplaySettings';
import { LlmSettingsForm } from '../components/LlmSettingsForm';
import { useConsent, useLlmSettings } from '../hooks/useLlm';

interface SectionProps {
  title: string;
  // A status pill, opposite the title.
  status?: ReactNode;
  children: ReactNode;
  ref?: Ref<HTMLDivElement>;
}

function Section({ title, status, children, ref }: SectionProps) {
  const titleId = useId();
  return (
    // Focusable by script only, for a link that leads to the section.
    <Card component="section" aria-labelledby={titleId} ref={ref} tabIndex={ref ? -1 : undefined} sx={{ '&:focus': { outline: 'none' } }}>
      <CardContent>
        <Stack spacing={2}>
          <Stack direction="row" spacing={1} sx={{ justifyContent: 'space-between', alignItems: 'center' }}>
            <Typography id={titleId} component="h2" sx={{ fontSize: 14, fontWeight: 700 }}>
              {title}
            </Typography>
            {status}
          </Stack>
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
    // Two columns on a wide screen: the assistant on the left, the account and display on the right.
    <Box
      sx={{
        display: 'grid',
        gridTemplateColumns: { xs: 'minmax(0, 1fr)', lg: 'minmax(0, 3fr) minmax(0, 2fr)' },
        gap: 2,
        alignItems: 'start',
        maxWidth: { xs: 720, lg: 1200 },
      }}
    >
      {error && (
        <Alert severity="error" sx={{ gridColumn: '1 / -1' }}>
          {error.message}
        </Alert>
      )}
      <Stack spacing={2}>
        {loaded && consent.data && settings.data !== undefined ? (
          <>
            <Section title={t('common:consent.title')} status={<ConsentStatus accepted={consent.data.accepted} />}>
              <ConsentCard consent={consent.data} />
            </Section>
            <Section title={t('common:llm.title')}>
              <LlmSettingsForm saved={settings.data} consented={consent.data.accepted} />
            </Section>
          </>
        ) : (
          !error && <CircularProgress aria-label={t('common:loading')} />
        )}
      </Stack>
      <Stack spacing={2}>
        <Section title={t('common:account.title')} ref={account}>
          <ChangePasswordForm />
        </Section>
        <Section title={t('common:display.title')}>
          <DisplaySettings />
        </Section>
      </Stack>
    </Box>
  );
}
