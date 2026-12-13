import { createTheme, type Theme } from '@mui/material/styles';
import type {} from '@mui/material/themeCssVarsAugmentation';

// The corner radii of section 9.2, in pixels.
interface Radii {
  xl: number;
  lg: number;
  md: number;
  sm: number;
}

// The mockup's card shadow, the stronger one of menus and drawers, and those of the chat's
// composer and prompt chips.
interface Shadow {
  card: string;
  float: string;
  composer: string;
  chip: string;
}

declare module '@mui/material/styles' {
  interface Theme {
    radii: Radii;
  }
  interface ThemeOptions {
    radii?: Radii;
  }
  interface Palette {
    accent: Palette['primary'];
    shadow: Shadow;
  }
  interface PaletteOptions {
    accent?: PaletteOptions['primary'];
    shadow?: Shadow;
  }
  interface TypeBackground {
    raised: string;
    primarySoft: string;
  }
}

declare module '@mui/material/Button' {
  interface ButtonPropsColorOverrides {
    accent: true;
  }
}

const RADII: Radii = { xl: 24, lg: 20, md: 16, sm: 12 };

// Smallest comfortable touch target on a phone, in pixels. Larger screens use the
// sizes of the mockup.
const TOUCH_TARGET = 44;
const DESKTOP_BUTTON = 36;
const DESKTOP_ROW = 38;
const DESKTOP_ICON = 18;
// A field is 37px high: its 23px line of text between these paddings.
const DESKTOP_FIELD_PADDING = 7;

function sized(theme: Theme, desktop: number) {
  return {
    [theme.breakpoints.down('sm')]: { minHeight: TOUCH_TARGET },
    [theme.breakpoints.up('sm')]: { minHeight: desktop },
  };
}

// The backgrounds of section 9.1, with --bg-raised and --primary-soft derived from the others.
function backgrounds(surface: string, border: string, primary: string, main: string) {
  return {
    default: main,
    paper: surface,
    raised: `color-mix(in srgb, ${surface} 50%, ${border})`,
    primarySoft: `color-mix(in srgb, ${primary} 13%, ${main})`,
  };
}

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
        error: { main: '#C23838', contrastText: '#FFFFFF' },
        background: backgrounds('#FFFFFF', '#E6E0F5', '#8B5CF6', '#F3F0F8'),
        text: { primary: '#3D3856', secondary: '#655E85' },
        divider: '#E6E0F5',
        shadow: {
          card: '0 5px 20px rgba(46,41,78,.07)',
          float: '0 16px 42px rgba(46,41,78,.17)',
          composer: '0 6px 24px rgba(46,41,78,.09)',
          chip: '0 2px 9px rgba(46,41,78,.045)',
        },
      },
    },
    dark: {
      palette: {
        primary: { main: '#A78BFA', contrastText: '#14121F' },
        secondary: { main: '#3D2C28', contrastText: '#F4F3FA' },
        accent: { main: '#E8B021', contrastText: '#14121F' },
        error: { main: '#E47770', contrastText: '#14121F' },
        background: backgrounds('#1F1C30', '#302B47', '#A78BFA', '#14121F'),
        text: { primary: '#E4E1EE', secondary: '#ABA4C7' },
        divider: '#302B47',
        shadow: {
          card: '0 5px 20px rgba(0,0,0,.18)',
          float: '0 16px 42px rgba(0,0,0,.42)',
          composer: '0 6px 24px rgba(46,41,78,.09)',
          chip: '0 2px 9px rgba(46,41,78,.045)',
        },
      },
    },
  },
  // Below md (mobile and portrait tablet) the sidebar becomes a drawer.
  breakpoints: { values: { xs: 0, sm: 768, md: 1024, lg: 1280, xl: 1536 } },
  radii: RADII,
  shape: { borderRadius: RADII.sm },
  typography: { fontFamily: '"Noto Sans Thai", sans-serif', button: { textTransform: 'none' } },
  components: {
    // MUI tints raised surfaces in dark mode, which would leave the palette.
    MuiPaper: { styleOverrides: { root: { backgroundImage: 'none' } } },
    // Surface color and shadow set cards, menus, dialogs and buttons apart, not outlines.
    MuiCard: {
      styleOverrides: {
        root: ({ theme }) => ({
          border: 'none',
          borderRadius: theme.radii.lg,
          boxShadow: theme.vars!.palette.shadow.card,
        }),
      },
    },
    MuiDialog: {
      styleOverrides: {
        paper: ({ theme }) => ({ borderRadius: theme.radii.xl, boxShadow: theme.vars!.palette.shadow.float }),
      },
    },
    // Menus are popovers too, as is the month picker.
    MuiPopover: {
      styleOverrides: {
        paper: ({ theme }) => ({ borderRadius: theme.radii.md, boxShadow: theme.vars!.palette.shadow.float }),
      },
    },
    // A drawer over the page, and the bottom sheet of a form on a phone.
    MuiDrawer: {
      styleOverrides: {
        root: ({ theme }) => ({
          variants: [
            {
              props: { variant: 'temporary' },
              style: { '& .MuiDrawer-paper': { boxShadow: theme.vars!.palette.shadow.float } },
            },
            {
              props: { anchor: 'bottom' },
              style: { '& .MuiDrawer-paper': { borderRadius: `${theme.radii.xl}px ${theme.radii.xl}px 0 0` } },
            },
          ],
        }),
      },
    },
    // Section 9.2: buttons are flat, with no shadow.
    MuiButton: {
      defaultProps: { disableElevation: true },
      styleOverrides: {
        root: ({ theme }) => ({
          ...sized(theme, DESKTOP_BUTTON),
          [theme.breakpoints.up('sm')]: {
            minHeight: DESKTOP_BUTTON,
            '& .MuiButton-icon .lucide': { width: DESKTOP_ICON, height: DESKTOP_ICON },
          },
          variants: [
            // On hover a filled button darkens a little rather than lifting.
            {
              props: { variant: 'contained', color: 'accent' },
              style: {
                '&:hover': { backgroundColor: `color-mix(in srgb, ${theme.vars!.palette.accent.main} 90%, #000)` },
              },
            },
            // The mockup's secondary button: a raised surface in place of the outline.
            {
              props: { variant: 'outlined' },
              // MUI draws the border again on a disabled button.
              style: {
                border: 'none',
                backgroundColor: theme.vars!.palette.background.raised,
                '&:hover': { backgroundColor: theme.vars!.palette.background.primarySoft },
                '&.Mui-disabled': { border: 'none' },
              },
            },
          ],
        }),
      },
    },
    MuiIconButton: {
      styleOverrides: {
        root: ({ theme }) => ({
          borderRadius: theme.radii.sm,
          [theme.breakpoints.down('sm')]: { minWidth: TOUCH_TARGET, minHeight: TOUCH_TARGET },
          [theme.breakpoints.up('sm')]: {
            minWidth: DESKTOP_BUTTON,
            minHeight: DESKTOP_BUTTON,
            '& .lucide': { width: DESKTOP_ICON, height: DESKTOP_ICON },
          },
        }),
      },
    },
    MuiToggleButton: {
      styleOverrides: {
        root: ({ theme }) => ({
          [theme.breakpoints.down('sm')]: { minWidth: TOUCH_TARGET, minHeight: TOUCH_TARGET },
          [theme.breakpoints.up('sm')]: { minHeight: DESKTOP_BUTTON, paddingTop: 6, paddingBottom: 6 },
          border: 'none',
          backgroundColor: theme.vars!.palette.background.raised,
          '&:hover': { backgroundColor: theme.vars!.palette.background.primarySoft },
          '&.Mui-disabled': { border: 'none' },
          '&.Mui-selected, &.Mui-selected:hover': {
            backgroundColor: theme.vars!.palette.secondary.main,
            color: theme.vars!.palette.secondary.contrastText,
          },
        }),
      },
    },
    MuiListItemButton: {
      styleOverrides: {
        root: ({ theme }) => ({
          [theme.breakpoints.down('sm')]: { minHeight: TOUCH_TARGET },
          borderRadius: theme.radii.sm,
          // MUI's padding makes a row with an icon 48px high.
          [theme.breakpoints.up('sm')]: {
            minHeight: DESKTOP_ROW,
            paddingTop: 4,
            paddingBottom: 4,
            '& .MuiListItemText-root': { marginTop: 2, marginBottom: 2 },
          },
          // A link in the sidebar. NavLink marks the current page.
          '&[href]': { color: theme.vars!.palette.text.secondary },
          '&:hover': { backgroundColor: theme.vars!.palette.background.raised, color: theme.vars!.palette.text.primary },
          '&[aria-current="page"], &[aria-current="page"]:hover': {
            backgroundColor: theme.vars!.palette.secondary.main,
            color: theme.vars!.palette.secondary.contrastText,
          },
        }),
      },
    },
    MuiMenuItem: {
      styleOverrides: {
        root: ({ theme }) => ({
          ...sized(theme, DESKTOP_BUTTON),
          '&:hover': { backgroundColor: theme.vars!.palette.background.raised },
        }),
      },
    },
    // Fields take the mockup's height on larger screens. A phone keeps MUI's, which is above 44px.
    MuiOutlinedInput: {
      styleOverrides: {
        root: ({ theme }) => ({
          // MUI darkens the outline to the text color on hover, which makes a field stand out too much.
          '&:hover:not(.Mui-focused):not(.Mui-error):not(.Mui-disabled) .MuiOutlinedInput-notchedOutline': {
            borderColor: `color-mix(in srgb, ${theme.vars!.palette.primary.main} 45%, ${theme.vars!.palette.divider})`,
          },
          [theme.breakpoints.up('sm')]: {
            '&.MuiInputBase-multiline': { paddingTop: DESKTOP_FIELD_PADDING, paddingBottom: DESKTOP_FIELD_PADDING },
          },
        }),
        input: ({ theme }) => ({
          [theme.breakpoints.up('sm')]: {
            '&:not(textarea)': {
              paddingTop: DESKTOP_FIELD_PADDING,
              paddingBottom: DESKTOP_FIELD_PADDING,
            },
          },
        }),
      },
    },
    // The label of an empty field sits in its middle.
    MuiInputLabel: {
      styleOverrides: {
        root: ({ theme }) => ({
          variants: [
            {
              props: { variant: 'outlined', shrink: false },
              style: {
                [theme.breakpoints.up('sm')]: { transform: `translate(14px, ${DESKTOP_FIELD_PADDING}px) scale(1)` },
              },
            },
          ],
        }),
      },
    },
    MuiCheckbox: { styleOverrides: { root: ({ theme }) => ({ [theme.breakpoints.down('sm')]: { padding: 10 } }) } },
    MuiRadio: { styleOverrides: { root: ({ theme }) => ({ [theme.breakpoints.down('sm')]: { padding: 10 } }) } },
    // MUI's switch is 38px high.
    MuiSwitch: {
      styleOverrides: {
        root: ({ theme }) => ({
          [theme.breakpoints.down('sm')]: {
            width: 64,
            height: TOUCH_TARGET,
            padding: 15,
            '& .MuiSwitch-switchBase': { padding: 12 },
          },
        }),
      },
    },
    MuiTabScrollButton: {
      styleOverrides: { root: ({ theme }) => ({ [theme.breakpoints.down('sm')]: { width: TOUCH_TARGET } }) },
    },
  },
});
