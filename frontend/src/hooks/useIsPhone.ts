import { useTheme } from '@mui/material/styles';
import useMediaQuery from '@mui/material/useMediaQuery';

/** Below the sm breakpoint. */
export function useIsPhone() {
  const theme = useTheme();
  return !useMediaQuery(theme.breakpoints.up('sm'), { noSsr: true });
}
