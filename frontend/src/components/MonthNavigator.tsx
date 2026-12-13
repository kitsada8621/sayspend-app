import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import IconButton from '@mui/material/IconButton';
import Popover from '@mui/material/Popover';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { monthOf, shiftMonth } from '../utils/date';
import { formatMonth, formatMonthName, formatYear } from '../utils/format';

interface Props {
  // YYYY-MM
  month: string;
  // Shown instead of the Month while something else decides what is listed.
  label?: string;
  onChange: (month: string) => void;
}

/** Arrows to the neighbouring Months and a picker for any other. */
export function MonthNavigator({ month, label, onChange }: Props) {
  const { t, i18n } = useTranslation();
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  // The year the picker is looking at.
  const [year, setYear] = useState(0);

  return (
    <Stack direction="row" sx={{ alignItems: 'center' }}>
      <IconButton aria-label={t('common:month.previous')} onClick={() => onChange(shiftMonth(month, -1))}>
        <ChevronLeft />
      </IconButton>
      <Button
        color="inherit"
        aria-haspopup="dialog"
        sx={{ minWidth: 180 }}
        onClick={(event) => {
          setYear(Number(month.slice(0, 4)));
          setAnchor(event.currentTarget);
        }}
      >
        {label ?? formatMonth(month, i18n.language)}
      </Button>
      <IconButton aria-label={t('common:month.next')} onClick={() => onChange(shiftMonth(month, 1))}>
        <ChevronRight />
      </IconButton>
      <Popover
        anchorEl={anchor}
        open={anchor !== null}
        onClose={() => setAnchor(null)}
        anchorOrigin={{ vertical: 'bottom', horizontal: 'center' }}
        transformOrigin={{ vertical: 'top', horizontal: 'center' }}
        slotProps={{ paper: { role: 'dialog', 'aria-label': t('common:month.pick'), sx: { p: 1 } } }}
      >
        <Stack direction="row" sx={{ alignItems: 'center', justifyContent: 'space-between' }}>
          <IconButton aria-label={t('common:month.previousYear')} onClick={() => setYear(year - 1)}>
            <ChevronLeft />
          </IconButton>
          <Typography>{formatYear(monthOf(year, 1), i18n.language)}</Typography>
          <IconButton aria-label={t('common:month.nextYear')} onClick={() => setYear(year + 1)}>
            <ChevronRight />
          </IconButton>
        </Stack>
        <Box sx={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 0.5 }}>
          {Array.from({ length: 12 }, (_, index) => monthOf(year, index + 1)).map((value) => (
            <Button
              key={value}
              color={value === month ? 'secondary' : 'inherit'}
              variant={value === month ? 'contained' : 'text'}
              aria-pressed={value === month}
              onClick={() => {
                onChange(value);
                setAnchor(null);
              }}
            >
              {formatMonthName(value, i18n.language)}
            </Button>
          ))}
        </Box>
      </Popover>
    </Stack>
  );
}
