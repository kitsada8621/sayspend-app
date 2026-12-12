import Stack from '@mui/material/Stack';
import { useColorScheme } from '@mui/material/styles';
import ToggleButton from '@mui/material/ToggleButton';
import ToggleButtonGroup from '@mui/material/ToggleButtonGroup';
import Typography from '@mui/material/Typography';
import { useTranslation } from 'react-i18next';
import { useLanguage } from '../hooks/useLanguage';
import { LANGUAGES, type Language } from '../utils/language';
import { THEME_MODES } from '../utils/themeModes';

export function DisplaySettings() {
  const { t } = useTranslation();
  const { language, setLanguage } = useLanguage();
  const { mode, setMode } = useColorScheme();

  return (
    <Stack spacing={2} sx={{ alignItems: 'flex-start' }}>
      <Typography>{t('common:language.label')}</Typography>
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
      <Typography>{t('common:theme.label')}</Typography>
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
    </Stack>
  );
}
