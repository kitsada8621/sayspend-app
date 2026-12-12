import Box from '@mui/material/Box';
import { useTheme } from '@mui/material/styles';
import { BarChart, PieChart } from 'echarts/charts';
import { GridComponent, LegendComponent, TooltipComponent } from 'echarts/components';
import * as echarts from 'echarts/core';
import { SVGRenderer } from 'echarts/renderers';
import { useEffect, useRef } from 'react';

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
  const { fontFamily } = useTheme().typography;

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
    chart.current!.setOption({ textStyle: { fontFamily }, ...option }, true);
  }, [option, fontFamily]);

  return <Box ref={element} role="img" aria-label={label} sx={{ height, minWidth: 0 }} />;
}
