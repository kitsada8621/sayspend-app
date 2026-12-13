import Box from '@mui/material/Box';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Stack from '@mui/material/Stack';
import type { ReactNode } from 'react';
import { Brand } from './Brand';
import { PreferenceMenus } from './PreferenceMenus';

/** A page outside the app shell: one card in the middle of the screen, the brand on top. */
export function AuthLayout({ brandAs, children }: { brandAs?: 'h1'; children: ReactNode }) {
  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', minHeight: '100dvh', p: 2 }}>
      <Box sx={{ display: 'flex', justifyContent: 'flex-end' }}>
        <PreferenceMenus />
      </Box>
      <Box component="main" sx={{ flexGrow: 1, display: 'grid', placeItems: 'center' }}>
        <Card sx={{ width: '100%', maxWidth: (theme) => theme.spacing(50) }}>
          <CardContent sx={{ p: 3, '&:last-child': { pb: 3 } }}>
            <Stack spacing={2.5}>
              <Box sx={{ display: 'flex', justifyContent: 'center' }}>
                <Brand nameAs={brandAs} />
              </Box>
              {children}
            </Stack>
          </CardContent>
        </Card>
      </Box>
    </Box>
  );
}
