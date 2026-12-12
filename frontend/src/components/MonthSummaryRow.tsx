import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import LinearProgress from '@mui/material/LinearProgress';
import Typography from '@mui/material/Typography';
import { useTranslation } from 'react-i18next';
import { useMonthSummary } from '../hooks/useMonthSummary';
import { formatMoney } from '../utils/format';

const TOTALS = ['income', 'fixedCost', 'expense', 'leftover'] as const;

/** Income, Fixed Cost, Expense and Leftover of a Month. */
export function MonthSummaryRow({ month }: { month: string }) {
  const { t, i18n } = useTranslation();
  const summary = useMonthSummary(month);

  if (summary.error) return <Alert severity="error">{summary.error.message}</Alert>;
  if (!summary.data) return <LinearProgress aria-label={t('common:loading')} />;

  const { data } = summary;
  return (
    <Box
      data-testid="month-summary"
      sx={{ display: 'grid', gridTemplateColumns: { xs: 'repeat(2, 1fr)', sm: 'repeat(4, 1fr)' }, gap: 1 }}
    >
      {TOTALS.map((total) => (
        <Card key={total} variant="outlined">
          <CardContent sx={{ '&:last-child': { pb: 2 } }}>
            <Typography variant="body2" color="text.secondary">
              {t(`common:summary.${total}`)}
            </Typography>
            <Typography variant="h6" component="p" sx={{ overflowWrap: 'anywhere' }}>
              {formatMoney(data[total], i18n.language)}
            </Typography>
          </CardContent>
        </Card>
      ))}
    </Box>
  );
}
