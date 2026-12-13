import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import { CalendarClock, ChartNoAxesCombined, CirclePlus, List } from 'lucide-react';
import { useTranslation } from 'react-i18next';

const PROMPTS = [
  { key: 'spent', Icon: ChartNoAxesCombined },
  { key: 'add', Icon: CirclePlus },
  { key: 'forecast', Icon: CalendarClock },
  { key: 'list', Icon: List },
] as const;

/** Example messages, sent on a click. */
export function PromptChips({ disabled, onPick }: { disabled: boolean; onPick: (content: string) => void }) {
  const { t } = useTranslation();

  return (
    // One row that scrolls on a phone; wrapped lines on larger screens.
    <Box
      sx={{
        display: 'flex',
        gap: { xs: 0.75, sm: 1 },
        flexWrap: { xs: 'nowrap', sm: 'wrap' },
        justifyContent: { xs: 'flex-start', sm: 'center' },
        overflowX: { xs: 'auto', sm: 'visible' },
        scrollbarWidth: 'none',
        // Room for the shadows, which a scrolling row would cut off.
        py: 0.5,
      }}
    >
      {PROMPTS.map(({ key, Icon }) => (
        <Button
          key={key}
          disabled={disabled}
          startIcon={<Icon />}
          onClick={() => onPick(t(`common:chat.prompts.${key}`))}
          sx={(theme) => ({
            flexShrink: 0,
            whiteSpace: 'nowrap',
            px: { xs: '10px', sm: '14px' },
            py: { xs: '7px', sm: '9px' },
            borderRadius: '24px',
            fontSize: { xs: 9, sm: 10 },
            fontWeight: 400,
            bgcolor: 'background.paper',
            color: 'text.secondary',
            boxShadow: theme.vars!.palette.shadow.chip,
            '& .MuiButton-startIcon': { color: 'primary.main' },
            '& .MuiButton-startIcon .lucide': { width: 14, height: 14 },
            '&:hover': { bgcolor: 'background.primarySoft', color: 'primary.main', transform: 'translateY(-1px)' },
          })}
        >
          {t(`common:chat.prompts.${key}`)}
        </Button>
      ))}
    </Box>
  );
}
