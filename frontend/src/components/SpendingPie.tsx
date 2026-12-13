import Box from '@mui/material/Box';
import { darken, lighten } from '@mui/material/styles';
import { useTranslation } from 'react-i18next';
import type { PieSlice } from '../types/dashboard';
import { formatMoney, formatPercent } from '../utils/format';
import { useSchemePalette } from '../hooks/useSchemePalette';
import { EChart } from './EChart';

/** How the spending of a Month splits, with the amount and share of every slice. */
export function SpendingPie({ slices, label }: { slices: PieSlice[]; label: string }) {
  const { t, i18n } = useTranslation();
  const palette = useSchemePalette();

  // Shades of the theme's colors, used again from the start when Categories outnumber them.
  const shades = [
    palette.accent.main,
    lighten(palette.primary.main, 0.45),
    darken(palette.accent.main, 0.35),
    darken(palette.primary.main, 0.4),
    lighten(palette.accent.main, 0.55),
    darken(palette.primary.main, 0.65),
    darken(palette.accent.main, 0.6),
    lighten(palette.primary.main, 0.75),
    lighten(palette.text.secondary, 0.5),
    darken(palette.text.secondary, 0.45),
  ];
  const items = slices.map((slice, index) => {
    if (slice.kind === 'fixedCost') return { ...slice, name: t('common:summary.fixedCost'), color: palette.primary.main };
    if (slice.kind === 'uncategorized') return { ...slice, name: t('common:expense.noCategory'), color: palette.text.secondary };
    return { ...slice, name: slice.category!.name, color: shades[index % shades.length] };
  });

  const option = {
    tooltip: { trigger: 'item', valueFormatter: (value: number) => formatMoney(String(value), i18n.language) },
    series: [
      {
        type: 'pie',
        radius: ['45%', '85%'],
        label: { show: false },
        itemStyle: { borderColor: palette.background.paper, borderWidth: 2 },
        data: items.map((item) => ({ name: item.name, value: Number(item.amount), itemStyle: { color: item.color } })),
      },
    ],
  };

  return (
    <>
      <EChart option={option} label={label} height={240} />
      {/* Label and value rows, a line between each. */}
      <Box
        component="ul"
        aria-label={label}
        sx={{ listStyle: 'none', m: 0, p: 0, fontSize: 13, '& > li + li': { borderTop: 1, borderColor: 'divider' } }}
      >
        {items.map((item) => (
          <Box
            component="li"
            key={item.category?.id ?? item.kind}
            sx={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', columnGap: 1, py: 1 }}
          >
            <Box aria-hidden sx={{ width: 12, height: 12, borderRadius: '50%', bgcolor: item.color, flexShrink: 0 }} />
            <Box component="span" sx={{ flexGrow: 1, minWidth: 0, overflowWrap: 'anywhere', color: 'text.secondary' }}>
              {item.name}
            </Box>
            <Box component="span" sx={{ fontWeight: 600 }}>
              {formatMoney(item.amount, i18n.language)}
            </Box>
            <Box component="span" sx={{ color: 'text.secondary' }}>
              {formatPercent(item.percent, i18n.language)}
            </Box>
          </Box>
        ))}
      </Box>
    </>
  );
}
