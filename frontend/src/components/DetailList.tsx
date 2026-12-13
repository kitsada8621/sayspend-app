import Box from '@mui/material/Box';
import type { ReactNode } from 'react';

/** The mockup's label and value rows, a line between each. */
export function DetailList({ children, fontSize }: { children: ReactNode; fontSize: number }) {
  return (
    <Box component="dl" sx={{ m: 0, fontSize, '& > div + div': { borderTop: 1, borderColor: 'divider' } }}>
      {children}
    </Box>
  );
}

export function DetailRow({ label, children }: { label: string; children: ReactNode }) {
  return (
    <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline', gap: 1.5, py: 1 }}>
      <Box component="dt" sx={{ color: 'text.secondary' }}>
        {label}
      </Box>
      <Box
        component="dd"
        sx={{ m: 0, display: 'flex', flexWrap: 'wrap', justifyContent: 'flex-end', columnGap: 1, fontWeight: 600 }}
      >
        {children}
      </Box>
    </Box>
  );
}
