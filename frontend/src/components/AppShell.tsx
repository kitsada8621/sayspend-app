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
import { ArrowLeftRight, LayoutDashboard, Menu, MessageSquare, Plus, Settings, Tags, Users } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Link, NavLink, Outlet } from 'react-router';
import { useSession } from '../hooks/useSession';
import { ConversationHistory } from './ConversationHistory';
import { PreferenceMenus } from './PreferenceMenus';
import { ProfileMenu } from './ProfileMenu';

const SIDEBAR_WIDTH = 260;

const MENU = [
  { to: '/', label: 'common:nav.chat', icon: MessageSquare },
  { to: '/expenses', label: 'common:nav.expenses', icon: ArrowLeftRight },
  { to: '/dashboard', label: 'common:nav.dashboard', icon: LayoutDashboard },
  { to: '/manage', label: 'common:nav.manage', icon: Tags },
  { to: '/settings', label: 'common:nav.settings', icon: Settings },
] as const;

// The API refuses everyone else; hiding the entry only saves them the trip.
const ADMIN_MENU = [{ to: '/admin/users', label: 'common:nav.users', icon: Users }] as const;

export function AppShell() {
  const { t } = useTranslation();
  const theme = useTheme();
  const isDesktop = useMediaQuery(theme.breakpoints.up('md'), { noSsr: true });
  const [drawerOpen, setDrawerOpen] = useState(false);
  const session = useSession();
  const isAdmin = session.status === 'authenticated' && session.user.role === 'admin';

  const sidebar = (
    <>
      <Toolbar>
        <Typography variant="h6" component="p">
          {t('common:app.name')}
        </Typography>
      </Toolbar>
      <Box sx={{ px: 1 }}>
        <Button component={Link} to="/" onClick={() => setDrawerOpen(false)} fullWidth variant="contained" color="accent" startIcon={<Plus />}>
          {t('common:chat.newChat')}
        </Button>
      </Box>
      <Box component="nav" aria-label={t('common:nav.label')}>
        <List>
          {[...MENU, ...(isAdmin ? ADMIN_MENU : [])].map(({ to, label, icon: Icon }) => (
            <ListItem key={to} disablePadding>
              {/* NavLink marks the current page with aria-current. */}
              <ListItemButton
                component={NavLink}
                to={to}
                onClick={() => setDrawerOpen(false)}
                sx={{ '&[aria-current="page"]': { bgcolor: 'secondary.main', color: 'secondary.contrastText' } }}
              >
                <ListItemIcon sx={{ color: 'primary.main' }}>
                  <Icon />
                </ListItemIcon>
                <ListItemText primary={t(label)} />
              </ListItemButton>
            </ListItem>
          ))}
        </List>
      </Box>
      <ConversationHistory onNavigate={() => setDrawerOpen(false)} />
      <Box sx={{ mt: 'auto', p: 1 }}>
        <ProfileMenu />
      </Box>
    </>
  );

  return (
    <Box sx={{ display: 'flex', minHeight: '100dvh' }}>
      <Drawer
        variant={isDesktop ? 'permanent' : 'temporary'}
        open={isDesktop || drawerOpen}
        onClose={() => setDrawerOpen(false)}
        sx={{ width: { md: SIDEBAR_WIDTH }, flexShrink: 0, '& .MuiDrawer-paper': { width: SIDEBAR_WIDTH } }}
      >
        {sidebar}
      </Drawer>
      <Box sx={{ flexGrow: 1, minWidth: 0 }}>
        <AppBar position="sticky" color="transparent" elevation={0} sx={{ bgcolor: 'background.default' }}>
          <Toolbar>
            {!isDesktop && (
              <IconButton edge="start" aria-label={t('common:nav.openMenu')} onClick={() => setDrawerOpen(true)}>
                <Menu />
              </IconButton>
            )}
            <Box sx={{ flexGrow: 1 }} />
            <PreferenceMenus />
          </Toolbar>
        </AppBar>
        <Box component="main" sx={{ p: 3 }}>
          <Outlet />
        </Box>
      </Box>
    </Box>
  );
}
