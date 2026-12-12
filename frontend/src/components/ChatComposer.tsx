import Button from '@mui/material/Button';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import { Send, Square } from 'lucide-react';
import type { KeyboardEvent, SyntheticEvent } from 'react';
import { useTranslation } from 'react-i18next';

// The API contract's limit, in characters.
const MAX_LENGTH = 4000;

interface Props {
  value: string;
  disabled: boolean;
  // True while a reply is being written.
  replying: boolean;
  stoppable: boolean;
  onChange: (value: string) => void;
  onSend: () => void;
  onStop: () => void;
}

export function ChatComposer({ value, disabled, replying, stoppable, onChange, onSend, onStop }: Props) {
  const { t } = useTranslation();
  const canSend = !disabled && !replying && !!value.trim();

  function submit(event: SyntheticEvent) {
    event.preventDefault();
    if (canSend) onSend();
  }

  function keyDown(event: KeyboardEvent) {
    const { key: pressed, shiftKey, nativeEvent } = event;
    // Enter that only finishes a word of an input method is not a send.
    if (pressed === 'Enter' && !shiftKey && !nativeEvent.isComposing) submit(event);
  }

  return (
    <Stack component="form" direction="row" spacing={1} onSubmit={submit} sx={{ alignItems: 'flex-end' }}>
      <TextField
        fullWidth
        multiline
        maxRows={6}
        value={value}
        disabled={disabled}
        placeholder={t('common:chat.input')}
        onChange={(event) => onChange(event.target.value)}
        onKeyDown={keyDown}
        slotProps={{ htmlInput: { 'aria-label': t('common:chat.input'), maxLength: MAX_LENGTH } }}
      />
      {replying ? (
        <Button variant="outlined" startIcon={<Square />} disabled={!stoppable} onClick={onStop}>
          {t('common:chat.stop')}
        </Button>
      ) : (
        <Button type="submit" variant="contained" color="accent" startIcon={<Send />} disabled={!canSend}>
          {t('common:chat.send')}
        </Button>
      )}
    </Stack>
  );
}
