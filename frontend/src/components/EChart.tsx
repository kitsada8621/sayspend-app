import Box from '@mui/material/Box';
import { useTheme } from '@mui/material/styles';
import { BarChart, PieChart } from 'echarts/charts';
import { GridComponent, LegendComponent, TooltipComponent } from 'echarts/components';
import * as echarts from 'echarts/core';
import { SVGRenderer } from 'echarts/renderers';
import { useEffect, useRef } from 'react';
import { useSchemePalette } from '../hooks/useSchemePalette';

echarts.use([BarChart, PieChart, GridComponent, LegendComponent, TooltipComponent, SVGRenderer]);

interface Props {
  option: echarts.EChartsCoreOption;
  // What the chart shows, for who cannot see it.
  label: string;
  height: number;
}

/** The one place that draws with ECharts. */
export function EChart({ option, label, height }: Props) {
  const element = useRef<HTMLDivElement>(null);
  const chart = useRef<echarts.ECharts>(null);
  const { radii, typography } = useTheme();
  const { fontFamily } = typography;
  const palette = useSchemePalette();

  useEffect(() => {
    const drawing = echarts.init(element.current!, undefined, { renderer: 'svg' });
    chart.current = drawing;
    // Not every environment has it, and without it the chart only keeps its first size.
    const observer = window.ResizeObserver && new ResizeObserver(() => drawing.resize());
    observer?.observe(element.current!);
    return () => {
      observer?.disconnect();
      drawing.dispose();
    };
  }, []);

  useEffect(() => {
    // Replaces what was drawn, so that nothing of another Month is left over.
    // Its own tooltip is a white box in either mode, so it takes the look of the theme's menus.
    const tooltip = {
      backgroundColor: palette.background.paper,
      borderWidth: 0,
      textStyle: { color: palette.text.primary },
      extraCssText: `border-radius:${radii.md}px;box-shadow:${palette.shadow.float}`,
      ...(option.tooltip as object),
    };
    chart.current!.setOption({ textStyle: { fontFamily }, ...option, tooltip }, true);
  }, [option, fontFamily, palette, radii]);

  return <Box ref={element} role="img" aria-label={label} sx={{ height, minWidth: 0 }} />;
}
