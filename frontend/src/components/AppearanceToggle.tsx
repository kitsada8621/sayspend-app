import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import { useColorScheme } from '@mui/material/styles';
import { Moon, Sun } from 'lucide-react';
import { useTranslation } from 'react-i18next';

// Switches between light and dark. Following the OS again is in Settings.
export function AppearanceToggle() {
  const { t } = useTranslation();
  const { mode, systemMode, setMode } = useColorScheme();
  const dark = (mode === 'system' ? systemMode : mode) === 'dark';
  const Icon = dark ? Sun : Moon;

  return (
    <Button
      variant="outlined"
      color="inherit"
      aria-label={t('common:appearance.label')}
      title={t('common:appearance.hint')}
      onClick={() => setMode(dark ? 'light' : 'dark')}
      sx={{
        flexShrink: 0,
        gap: 0.875,
        px: { xs: 0, sm: 1.5 },
        minWidth: { xs: 44, sm: 0 },
        fontSize: 14,
        fontWeight: 400,
        color: 'text.secondary',
      }}
    >
      <Icon size={15} />
      {/* A phone has room for the icon only. */}
      <Box component="span" sx={{ display: { xs: 'none', sm: 'inline' } }}>
        {t('common:appearance.label')}
      </Box>
    </Button>
  );
}
