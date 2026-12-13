import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import IconButton from '@mui/material/IconButton';
import InputAdornment from '@mui/material/InputAdornment';
import MenuItem from '@mui/material/MenuItem';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import { Eye, EyeOff } from 'lucide-react';
import { useState, type SyntheticEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { useSaveLlmSettings, useTestLlmSettings } from '../hooks/useLlm';
import { LLM_PROVIDERS, type LlmSettings } from '../types/llm';
import { keyMustBeReentered, llmErrors, llmFormValues, llmInput, type LlmFormValues } from '../utils/llmForm';
import { DeleteApiKeyDialog } from './DeleteApiKeyDialog';
import { DetailList, DetailRow } from './DetailList';

interface Props {
  saved: LlmSettings | null;
  // Without Consent nothing may be tested or saved.
  consented: boolean;
}

export function LlmSettingsForm({ saved, consented }: Props) {
  const { t } = useTranslation();
  const save = useSaveLlmSettings();
  const test = useTestLlmSettings();
  const [values, setValues] = useState(() => llmFormValues(saved));
  const [submitted, setSubmitted] = useState(false);
  const [changingKey, setChangingKey] = useState(false);
  const [showKey, setShowKey] = useState(false);
  const [deleting, setDeleting] = useState(false);

  const errors = llmErrors(values, saved);
  const reenter = keyMustBeReentered(values, saved);
  const askForKey = !saved?.hasApiKey || changingKey || reenter;
  const failure = save.error ? save : test;

  function change(patch: Partial<LlmFormValues>) {
    setValues((current) => ({ ...current, ...patch }));
    // What the server said was about the old values.
    save.reset();
    test.reset();
  }

  // The hidden key field sends nothing, so the stored key is used.
  const input = () => llmInput({ ...values, apiKey: askForKey ? values.apiKey : '' });

  function submit(action: 'save' | 'test') {
    setSubmitted(true);
    save.reset();
    test.reset();
    if (errors.size > 0) return;
    if (action === 'test') test.mutate(input());
    else {
      save.mutate(input(), {
        onSuccess: () => {
          setValues((current) => ({ ...current, apiKey: '' }));
          setChangingKey(false);
          setShowKey(false);
          setSubmitted(false);
        },
      });
    }
  }

  function field(name: keyof LlmFormValues, label: string, hint?: string) {
    const code = submitted ? errors.get(name) : undefined;
    const message = code ? t(code) : failure.fieldErrors.get(name);
    return {
      fullWidth: true,
      label,
      value: values[name],
      onChange: (event: { target: { value: string } }) => change({ [name]: event.target.value }),
      error: !!message,
      helperText: message ?? hint,
    } as const;
  }

  return (
    <Stack
      component="form"
      noValidate
      spacing={2}
      onSubmit={(event: SyntheticEvent) => {
        event.preventDefault();
        if (consented) submit('save');
      }}
    >
      <TextField select {...field('provider', t('common:llm.provider'))}>
        {LLM_PROVIDERS.map((provider) => (
          <MenuItem key={provider} value={provider}>
            {t(`common:llm.providers.${provider}`)}
          </MenuItem>
        ))}
      </TextField>
      <TextField
        {...field(
          'baseUrl',
          t('common:llm.baseUrl'),
          values.provider === 'openaiCompatible' ? undefined : t('common:llm.baseUrlHint'),
        )}
        type="url"
      />
      <TextField {...field('model', t('common:llm.model'))} />
      {askForKey ? (
        <TextField
          {...field(
            'apiKey',
            t('common:llm.apiKey'),
            reenter
              ? t('common:llm.apiKeyAgain')
              : values.provider === 'openaiCompatible'
                ? t('common:llm.apiKeyOptional')
                : undefined,
          )}
          type={showKey ? 'text' : 'password'}
          autoComplete="off"
          slotProps={{
            input: {
              endAdornment: (
                <InputAdornment position="end">
                  <IconButton
                    aria-label={t(showKey ? 'common:llm.hideKey' : 'common:llm.showKey')}
                    onClick={() => setShowKey(!showKey)}
                  >
                    {showKey ? <EyeOff /> : <Eye />}
                  </IconButton>
                </InputAdornment>
              ),
            },
          }}
        />
      ) : null}
      {saved?.hasApiKey && (
        <Box>
          <DetailList fontSize={13}>
            <DetailRow label={t('common:llm.savedKey')}>{saved.apiKeyMasked}</DetailRow>
          </DetailList>
          <Stack direction="row" spacing={1} useFlexGap sx={{ flexWrap: 'wrap', justifyContent: 'flex-end' }}>
            {!reenter && (
              <Button
                onClick={() => {
                  setChangingKey(!changingKey);
                  change({ apiKey: '' });
                }}
              >
                {t(changingKey ? 'common:llm.keepKey' : 'common:llm.change')}
              </Button>
            )}
            <Button color="error" onClick={() => setDeleting(true)}>
              {t('common:llm.deleteKey')}
            </Button>
          </Stack>
        </Box>
      )}
      {!consented && <Alert severity="info">{t('common:llm.needsConsent')}</Alert>}
      {failure.error && failure.fieldErrors.size === 0 && <Alert severity="error">{failure.error.message}</Alert>}
      {test.isSuccess && <Alert severity="success">{t('common:llm.tested')}</Alert>}
      {save.isSuccess && <Alert severity="success">{t('common:llm.saved')}</Alert>}
      <Stack direction="row" spacing={1} sx={{ justifyContent: 'flex-end' }}>
        <Button variant="outlined" disabled={!consented || save.isPending} loading={test.isPending} onClick={() => submit('test')}>
          {t('common:llm.test')}
        </Button>
        <Button type="submit" variant="contained" color="accent" disabled={!consented || test.isPending} loading={save.isPending}>
          {t('common:llm.save')}
        </Button>
      </Stack>
      <DeleteApiKeyDialog open={deleting} onClose={() => setDeleting(false)} />
    </Stack>
  );
}
