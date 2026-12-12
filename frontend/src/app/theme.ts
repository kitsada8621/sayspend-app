import { createTheme } from '@mui/material/styles';

declare module '@mui/material/styles' {
  interface Palette {
    accent: Palette['primary'];
  }
  interface PaletteOptions {
    accent?: PaletteOptions['primary'];
  }
}

declare module '@mui/material/Button' {
  interface ButtonPropsColorOverrides {
    accent: true;
  }
}

// Smallest comfortable touch target, in pixels.
const TOUCH_TARGET = 44;

// The default mode follows the OS; MUI persists a user override.
// Colors come from section 9.1 of docs/product/ui-prototype.md in sayspend-ctx.
export const theme = createTheme({
  cssVariables: { colorSchemeSelector: 'class' },
  colorSchemes: {
    light: {
      palette: {
        primary: { main: '#8B5CF6', contrastText: '#FFFFFF' },
        secondary: { main: '#FFEDD5', contrastText: '#2E294E' },
        accent: { main: '#F59E0B', contrastText: '#2E294E' },
        background: { default: '#FDFBFF', paper: '#F5F2FA' },
        text: { primary: '#2E294E', secondary: '#655E85' },
        divider: '#E6E0F5',
      },
    },
    dark: {
      palette: {
        primary: { main: '#A78BFA', contrastText: '#14121F' },
        secondary: { main: '#3D2C28', contrastText: '#F4F3FA' },
        accent: { main: '#FACC15', contrastText: '#14121F' },
        background: { default: '#14121F', paper: '#1F1C30' },
        text: { primary: '#F4F3FA', secondary: '#ABA4C7' },
        divider: '#302B47',
      },
    },
  },
  // Below md (mobile and portrait tablet) the sidebar becomes a drawer.
  breakpoints: { values: { xs: 0, sm: 768, md: 1024, lg: 1280, xl: 1536 } },
  typography: { fontFamily: '"Noto Sans Thai", sans-serif' },
  components: {
    // MUI tints raised surfaces in dark mode, which would leave the palette.
    MuiPaper: { styleOverrides: { root: { backgroundImage: 'none' } } },
    MuiButton: { styleOverrides: { root: { minHeight: TOUCH_TARGET } } },
    MuiIconButton: { styleOverrides: { root: { minWidth: TOUCH_TARGET, minHeight: TOUCH_TARGET } } },
    MuiListItemButton: { styleOverrides: { root: { minHeight: TOUCH_TARGET } } },
    MuiToggleButton: { styleOverrides: { root: { minHeight: TOUCH_TARGET } } },
    MuiMenuItem: { styleOverrides: { root: { minHeight: TOUCH_TARGET } } },
  },
});
