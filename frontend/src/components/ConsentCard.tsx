import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Checkbox from '@mui/material/Checkbox';
import FormControlLabel from '@mui/material/FormControlLabel';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import { Check, Clock } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useAcceptConsent, useWithdrawConsent } from '../hooks/useLlm';
import { CONSENT_TEXT_VERSION, type Consent } from '../types/llm';
import { formatTimestampDay } from '../utils/format';
import { DetailList, DetailRow } from './DetailList';
import { StatusPill } from './StatusPill';

export function ConsentStatus({ accepted }: { accepted: boolean }) {
  const { t } = useTranslation();
  return (
    <StatusPill
      muted={!accepted}
      icon={accepted ? Check : Clock}
      label={t(accepted ? 'common:consent.status.accepted' : 'common:consent.status.notAccepted')}
    />
  );
}

export function ConsentCard({ consent }: { consent: Consent }) {
  const { t, i18n } = useTranslation();
  const accept = useAcceptConsent();
  const withdraw = useWithdrawConsent();
  const [agreed, setAgreed] = useState(false);
  const error = accept.error ?? withdraw.error;

  return (
    <Stack spacing={2} sx={{ alignItems: 'flex-start' }}>
      {error && <Alert severity="error">{error.message}</Alert>}
      <Typography>{t('common:consent.text')}</Typography>
      {consent.accepted ? (
        <>
          {consent.acceptedAt && (
            <Box sx={{ alignSelf: 'stretch' }}>
              <DetailList fontSize={13}>
                <DetailRow label={t('common:consent.acceptedOn')}>
                  {formatTimestampDay(consent.acceptedAt, i18n.language)}
                </DetailRow>
              </DetailList>
            </Box>
          )}
          <Button
            variant="outlined"
            color="error"
            loading={withdraw.isPending}
            onClick={() => withdraw.mutate(undefined, { onSuccess: () => setAgreed(false) })}
          >
            {t('common:consent.withdraw')}
          </Button>
        </>
      ) : consent.currentVersion !== CONSENT_TEXT_VERSION ? (
        // A cached copy of the app must not record acceptance of a text it does not show.
        <Alert severity="info">{t('common:consent.outdated')}</Alert>
      ) : (
        <>
          <FormControlLabel
            control={<Checkbox checked={agreed} onChange={(event) => setAgreed(event.target.checked)} />}
            label={t('common:consent.agree')}
          />
          <Button
            variant="contained"
            color="accent"
            disabled={!agreed}
            loading={accept.isPending}
            onClick={() => accept.mutate(consent.currentVersion)}
          >
            {t('common:consent.accept')}
          </Button>
        </>
      )}
    </Stack>
  );
}
