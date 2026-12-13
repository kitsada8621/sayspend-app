import Button from '@mui/material/Button';
import IconButton from '@mui/material/IconButton';
import InputAdornment from '@mui/material/InputAdornment';
import Popover from '@mui/material/Popover';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import { CalendarRange, X } from 'lucide-react';
import { useId, useState, type KeyboardEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { shiftDay, today } from '../utils/date';
import { formatDay } from '../utils/format';

export interface DateRange {
  from: string;
  to: string;
}

interface Props extends DateRange {
  // What the server refused, by query parameter.
  errors: Map<string, string>;
  sx?: object;
  onChange: (range: DateRange) => void;
}

// Ranges that end today, by their length in days.
const PRESETS = [7, 30] as const;

/** One field for a range of days: it opens two date inputs and a few common ranges. */
export function DateRangeField({ from, to, errors, sx, onChange }: Props) {
  const { t, i18n } = useTranslation();
  // The field, while its popover is open.
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  const open = anchor !== null;
  const popoverId = useId();
  const set = !!(from || to);
  const error = errors.get('from') ?? errors.get('to');

  const day = (value: string) => (value ? formatDay(value, i18n.language) : '…');
  const text = set ? `${day(from)} – ${day(to)}` : '';

  function keyDown(event: KeyboardEvent<HTMLElement>) {
    if (event.key === 'Enter' || event.key === ' ' || event.key === 'ArrowDown') {
      event.preventDefault();
      setAnchor(event.currentTarget);
    }
  }

  function date(name: keyof DateRange, label: string) {
    return (
      <TextField
        type="date"
        label={label}
        value={name === 'from' ? from : to}
        onChange={(event) => onChange({ from, to, [name]: event.target.value })}
        error={errors.has(name)}
        helperText={errors.get(name)}
        slotProps={{ inputLabel: { shrink: true } }}
      />
    );
  }

  return (
    <>
      <TextField
        sx={sx}
        label={t('common:expense.filter.range')}
        placeholder={t('common:expense.filter.wholeMonth')}
        value={text}
        error={!!error}
        helperText={error}
        onClick={(event) => setAnchor(event.currentTarget)}
        onKeyDown={keyDown}
        slotProps={{
          inputLabel: { shrink: true },
          htmlInput: { readOnly: true, 'aria-haspopup': 'dialog', 'aria-expanded': open, 'aria-controls': open ? popoverId : undefined },
          input: {
            sx: { cursor: 'pointer', '& input': { cursor: 'pointer' } },
            endAdornment: (
              <InputAdornment position="end">
                {set ? (
                  <IconButton
                    edge="end"
                    size="small"
                    aria-label={t('common:expense.filter.clearRange')}
                    onClick={(event) => {
                      event.stopPropagation();
                      onChange({ from: '', to: '' });
                    }}
                  >
                    <X />
                  </IconButton>
                ) : (
                  <CalendarRange aria-hidden size={18} />
                )}
              </InputAdornment>
            ),
          },
        }}
      />
      <Popover
        id={popoverId}
        open={open}
        anchorEl={anchor}
        onClose={() => setAnchor(null)}
        anchorOrigin={{ vertical: 'bottom', horizontal: 'left' }}
        slotProps={{ paper: { role: 'dialog', 'aria-label': t('common:expense.filter.range'), sx: { p: 2, mt: 1, width: 320, maxWidth: 'calc(100vw - 32px)' } } }}
      >
        <Stack spacing={2}>
          <Stack direction="row" spacing={1}>
            {PRESETS.map((days) => (
              <Button
                key={days}
                variant="outlined"
                size="small"
                onClick={() => onChange({ from: shiftDay(today(), 1 - days), to: today() })}
              >
                {t('common:expense.filter.lastDays', { count: days })}
              </Button>
            ))}
          </Stack>
          {date('from', t('common:expense.filter.from'))}
          {date('to', t('common:expense.filter.to'))}
          <Button variant="contained" color="accent" onClick={() => setAnchor(null)} sx={{ alignSelf: 'flex-end' }}>
            {t('common:expense.filter.done')}
          </Button>
        </Stack>
      </Popover>
    </>
  );
}
