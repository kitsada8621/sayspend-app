import { useColorScheme, useTheme } from '@mui/material/styles';
import type {} from '@mui/material/themeCssVarsAugmentation';

/** The palette of the mode on screen. A chart needs color values, which CSS variables are not. */
export function useSchemePalette() {
  const theme = useTheme();
  const { mode, systemMode } = useColorScheme();
  const scheme = (mode === 'system' ? systemMode : mode) ?? 'light';
  return theme.colorSchemes[scheme]!.palette;
}
