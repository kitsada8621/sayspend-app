import Box from '@mui/material/Box';
import IconButton from '@mui/material/IconButton';
import InputBase from '@mui/material/InputBase';
import { ArrowUp, Square } from 'lucide-react';
import type { KeyboardEvent, SyntheticEvent } from 'react';
import { useTranslation } from 'react-i18next';

// The API contract's limit, in characters.
const MAX_LENGTH = 4000;

// The mockup's send button, grown to a touch target on a phone.
const BUTTON_SIZE = { xs: 44, sm: 37 };
const BUTTON_SX = { width: BUTTON_SIZE, height: BUTTON_SIZE, flexShrink: 0, borderRadius: '14px' };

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
    <Box
      component="form"
      onSubmit={submit}
      sx={(theme) => ({
        display: 'flex',
        alignItems: 'flex-end',
        gap: '9px',
        padding: '8px 9px 8px 13px',
        border: '1px solid',
        borderColor: 'divider',
        borderRadius: '19px',
        bgcolor: disabled ? 'background.raised' : 'background.paper',
        boxShadow: theme.vars!.palette.shadow.composer,
        [theme.breakpoints.up('sm')]: { padding: '10px 11px 10px 16px', borderRadius: '23px' },
        '&:focus-within': {
          borderColor: `color-mix(in srgb, ${theme.vars!.palette.primary.main} 55%, transparent)`,
          boxShadow: `0 0 0 3px color-mix(in srgb, ${theme.vars!.palette.primary.main} 12%, transparent), ${theme.vars!.palette.shadow.composer}`,
        },
      })}
    >
      <InputBase
        fullWidth
        multiline
        maxRows={6}
        value={value}
        disabled={disabled}
        placeholder={t('common:chat.placeholder')}
        onChange={(event) => onChange(event.target.value)}
        onKeyDown={keyDown}
        inputProps={{ 'aria-label': t('common:chat.input'), maxLength: MAX_LENGTH }}
        sx={{ minHeight: BUTTON_SIZE, py: 0.5, fontSize: 12, lineHeight: 1.7 }}
      />
      {replying ? (
        <IconButton
          aria-label={t('common:chat.stop')}
          disabled={!stoppable}
          onClick={onStop}
          sx={{ ...BUTTON_SX, bgcolor: 'background.raised', color: 'text.primary' }}
        >
          <Square size={18} />
        </IconButton>
      ) : (
        <IconButton
          type="submit"
          aria-label={t('common:chat.send')}
          disabled={!canSend}
          sx={{
            ...BUTTON_SX,
            bgcolor: 'accent.main',
            color: 'accent.contrastText',
            '&:hover': { bgcolor: 'accent.main', filter: 'brightness(.96)', transform: 'translateY(-1px)' },
            '&.Mui-disabled': { bgcolor: 'accent.main', color: 'accent.contrastText', opacity: 0.5 },
          }}
        >
          <ArrowUp size={18} />
        </IconButton>
      )}
    </Box>
  );
}
