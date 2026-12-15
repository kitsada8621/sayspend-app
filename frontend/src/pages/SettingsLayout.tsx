import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import { useTheme } from '@mui/material/styles';
import useMediaQuery from '@mui/material/useMediaQuery';
import { ArrowLeft } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Link, Navigate, Outlet, useMatch } from 'react-router';
import { SettingsMenu } from '../components/SettingsMenu';

const CONTENT_WIDTH = 720;
const MENU_WIDTH = 240;

export function SettingsLayout() {
  const { t } = useTranslation();
  const theme = useTheme();
  const isDesktop = useMediaQuery(theme.breakpoints.up('md'), { noSsr: true });
  const atRoot = useMatch('/settings') !== null;

  if (atRoot && isDesktop) return <Navigate to="/settings/profile" replace />;

  if (!isDesktop) {
    // A phone gets the list, then each sub-page on its own with a way back.
    return atRoot ? (
      <Box sx={{ maxWidth: CONTENT_WIDTH }}>
        <SettingsMenu showChevron />
      </Box>
    ) : (
      <Box sx={{ maxWidth: CONTENT_WIDTH }}>
        <Button component={Link} to="/settings" startIcon={<ArrowLeft />} sx={{ mb: 2, alignSelf: 'flex-start' }}>
          {t('common:settings.back')}
        </Button>
        <Outlet />
      </Box>
    );
  }

  return (
    <Box sx={{ display: 'flex', gap: 3, alignItems: 'flex-start' }}>
      <Box sx={{ width: MENU_WIDTH, flexShrink: 0 }}>
        <SettingsMenu showChevron={false} />
      </Box>
      <Box sx={{ flexGrow: 1, minWidth: 0, maxWidth: CONTENT_WIDTH }}>
        <Outlet />
      </Box>
    </Box>
  );
}
