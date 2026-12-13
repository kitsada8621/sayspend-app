import { useTranslation } from 'react-i18next';
import type { MonthBar } from '../types/dashboard';
import { formatCompact, formatMoney, formatShortMonth } from '../utils/format';
import { useSchemePalette } from '../hooks/useSchemePalette';
import { EChart } from './EChart';

/** Income beside spending, Month by Month. */
export function MonthBars({ bars, label }: { bars: MonthBar[]; label: string }) {
  const { t, i18n } = useTranslation();
  const palette = useSchemePalette();
  const text = { color: palette.text.secondary };

  const series = [
    { total: 'income' as const, color: palette.primary.main },
    { total: 'spending' as const, color: palette.accent.main },
  ].map(({ total, color }) => ({
    type: 'bar',
    name: t(`common:summary.${total}`),
    itemStyle: { color },
    data: bars.map((bar) => Number(bar[total])),
  }));
  const option = {
    tooltip: {
      trigger: 'axis',
      axisPointer: { lineStyle: text },
      valueFormatter: (value: number) => formatMoney(String(value), i18n.language),
    },
    // Names the bars only: its items are smaller than a touch target.
    legend: { bottom: 0, textStyle: text, selectedMode: false },
    grid: { left: 0, right: 0, top: 16, bottom: 40, containLabel: true },
    xAxis: {
      type: 'category',
      data: bars.map((bar) => formatShortMonth(bar.month, i18n.language)),
      // Every Month is named, also on a phone.
      axisLabel: { ...text, interval: 0 },
      axisLine: { lineStyle: { color: palette.divider } },
    },
    yAxis: {
      type: 'value',
      axisLabel: { ...text, formatter: (value: number) => formatCompact(value, i18n.language) },
      splitLine: { lineStyle: { color: palette.divider } },
    },
    series,
  };

  return <EChart option={option} label={label} height={320} />;
}
