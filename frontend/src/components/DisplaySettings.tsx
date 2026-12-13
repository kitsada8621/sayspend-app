import Divider from '@mui/material/Divider';
import Stack from '@mui/material/Stack';
import { useColorScheme } from '@mui/material/styles';
import ToggleButton from '@mui/material/ToggleButton';
import ToggleButtonGroup from '@mui/material/ToggleButtonGroup';
import Typography from '@mui/material/Typography';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { useLanguage } from '../hooks/useLanguage';
import { LANGUAGES, type Language } from '../utils/language';
import { THEME_MODES } from '../utils/themeModes';

function Preference({ label, children }: { label: string; children: ReactNode }) {
  return (
    <Stack direction="row" useFlexGap spacing={1.5} sx={{ flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between' }}>
      <Typography sx={{ fontSize: 13, color: 'text.secondary' }}>{label}</Typography>
      {children}
    </Stack>
  );
}

export function DisplaySettings() {
  const { t } = useTranslation();
  const { language, setLanguage } = useLanguage();
  const { mode, setMode } = useColorScheme();

  return (
    // Each preference is a row, its choices on the right and a line between the rows.
    <Stack divider={<Divider />} spacing={1.5}>
      <Preference label={t('common:language.label')}>
        <ToggleButtonGroup
          exclusive
          value={language}
          aria-label={t('common:language.label')}
          // Null when the selected one is pressed again.
          onChange={(_, next: Language | null) => next && setLanguage(next)}
        >
          {LANGUAGES.map((value) => (
            <ToggleButton key={value} value={value}>
              {t(`common:language.${value}`)}
            </ToggleButton>
          ))}
        </ToggleButtonGroup>
      </Preference>
      <Preference label={t('common:theme.label')}>
        <ToggleButtonGroup
          exclusive
          value={mode}
          aria-label={t('common:theme.label')}
          onChange={(_, next: (typeof THEME_MODES)[number] | null) => next && setMode(next)}
        >
          {THEME_MODES.map((value) => (
            <ToggleButton key={value} value={value}>
              {t(`common:theme.${value}`)}
            </ToggleButton>
          ))}
        </ToggleButtonGroup>
      </Preference>
    </Stack>
  );
}
