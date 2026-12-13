import AppBar from '@mui/material/AppBar';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Drawer from '@mui/material/Drawer';
import IconButton from '@mui/material/IconButton';
import List from '@mui/material/List';
import ListItem from '@mui/material/ListItem';
import ListItemButton from '@mui/material/ListItemButton';
import ListItemIcon from '@mui/material/ListItemIcon';
import ListItemText from '@mui/material/ListItemText';
import { useTheme } from '@mui/material/styles';
import Toolbar from '@mui/material/Toolbar';
import Typography from '@mui/material/Typography';
import useMediaQuery from '@mui/material/useMediaQuery';
import { ArrowLeftRight, LayoutDashboard, Menu, MessageSquare, Settings, SquarePen, Tags, Users, Wallet } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Link, NavLink, Outlet } from 'react-router';
import { usePageTitle } from '../hooks/usePageTitle';
import { useSession } from '../hooks/useSession';
import { ADMIN_PAGES, PAGES } from '../utils/pages';
import { AppearanceToggle } from './AppearanceToggle';
import { AccountRow } from './AccountRow';
import { ConversationHistory } from './ConversationHistory';

const SIDEBAR_WIDTH = 272;

const ICONS = {
  '/': MessageSquare,
  '/expenses': ArrowLeftRight,
  '/dashboard': LayoutDashboard,
  '/manage': Tags,
  '/settings': Settings,
  '/admin/users': Users,
} as const;

export function AppShell() {
  const { t } = useTranslation();
  const theme = useTheme();
  const isDesktop = useMediaQuery(theme.breakpoints.up('md'), { noSsr: true });
  const [drawerOpen, setDrawerOpen] = useState(false);
  const session = useSession();
  const title = usePageTitle();
  const isAdmin = session.status === 'authenticated' && session.user.role === 'admin';

  const closeDrawer = () => setDrawerOpen(false);

  const sidebar = (
    <>
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.125, px: 0.875, pb: 2.125 }}>
        <Box
          sx={{
            display: 'grid',
            placeItems: 'center',
            width: 38,
            height: 38,
            borderRadius: '14px',
            bgcolor: 'primary.main',
            color: 'primary.contrastText',
          }}
        >
          <Wallet size={19} />
        </Box>
        <Box>
          <Typography sx={{ fontSize: 18, fontWeight: 700, letterSpacing: '-.4px', lineHeight: 1.3 }}>
            {t('common:app.name')}
          </Typography>
          <Typography sx={{ fontSize: 10, color: 'text.secondary' }}>{t('common:app.subtitle')}</Typography>
        </Box>
      </Box>
      <Button
        component={Link}
        to="/"
        onClick={closeDrawer}
        fullWidth
        variant="contained"
        color="accent"
        startIcon={<SquarePen />}
        sx={{
          flexShrink: 0,
          justifyContent: 'flex-start',
          gap: 0.25,
          py: 1.5,
          px: 1.75,
          fontSize: 13,
          fontWeight: 600,
          borderRadius: (theme) => `${theme.radii.md}px`,
          boxShadow: (theme) => `0 4px 12px color-mix(in srgb, ${theme.vars!.palette.accent.main} 22%, transparent)`,
          '&:hover': { transform: 'translateY(-1px)' },
        }}
      >
        {t('common:chat.start')}
      </Button>
      <ConversationHistory onNavigate={closeDrawer} />
      <Box component="nav" aria-label={t('common:nav.label')} sx={{ mt: 'auto', pt: 1.5 }}>
        <List disablePadding>
          {/* The API refuses everyone else; hiding the entry only saves them the trip. */}
          {[...PAGES, ...(isAdmin ? ADMIN_PAGES : [])].map(({ to, label }) => {
            const Icon = ICONS[to];
            return (
            <ListItem key={to} disablePadding>
              {/* NavLink marks the current page with aria-current. */}
              <ListItemButton
                component={NavLink}
                to={to}
                onClick={closeDrawer}
                sx={{ gap: 1.25, px: 1.5 }}
              >
                <ListItemIcon sx={{ minWidth: 0, color: 'inherit' }}>
                  <Icon size={16} />
                </ListItemIcon>
                <ListItemText primary={t(label)} slotProps={{ primary: { sx: { fontSize: 12 } } }} />
              </ListItemButton>
            </ListItem>
            );
          })}
        </List>
      </Box>
      <AccountRow onNavigate={closeDrawer} />
    </>
  );

  return (
    <Box sx={{ display: 'flex', minHeight: '100dvh' }}>
      <Drawer
        variant={isDesktop ? 'permanent' : 'temporary'}
        open={isDesktop || drawerOpen}
        onClose={() => setDrawerOpen(false)}
        sx={{
          width: { md: SIDEBAR_WIDTH },
          flexShrink: 0,
          '& .MuiDrawer-paper': { width: SIDEBAR_WIDTH, border: 'none', pt: 2.375, px: 1.75, pb: 1.875 },
        }}
      >
        {sidebar}
      </Drawer>
      <Box sx={{ display: 'flex', flexDirection: 'column', flexGrow: 1, minWidth: 0 }}>
        <AppBar position="sticky" color="transparent" elevation={0} sx={{ bgcolor: 'background.default' }}>
          <Toolbar
            disableGutters
            sx={{ gap: { xs: 0.875, sm: 1.25 }, px: { xs: 1.5, sm: 3.75 }, height: 66, minHeight: { xs: 66 } }}
          >
            {!isDesktop && (
              <IconButton aria-label={t('common:nav.openMenu')} onClick={() => setDrawerOpen(true)}>
                <Menu />
              </IconButton>
            )}
            <Typography component="h1" noWrap sx={{ flexGrow: 1, minWidth: 0, fontSize: 13, fontWeight: 600 }}>
              {title}
            </Typography>
            <AppearanceToggle />
          </Toolbar>
        </AppBar>
        <Box component="main" sx={{ display: 'flex', flexDirection: 'column', flexGrow: 1, p: 3 }}>
          <Outlet />
        </Box>
      </Box>
    </Box>
  );
}
