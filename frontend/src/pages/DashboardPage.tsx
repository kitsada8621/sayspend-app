import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import LinearProgress from '@mui/material/LinearProgress';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { MonthBars } from '../components/MonthBars';
import { MonthNavigator } from '../components/MonthNavigator';
import { PageTitle } from '../components/PageTitle';
import { SpendingPie } from '../components/SpendingPie';
import { useDashboard } from '../hooks/useDashboard';
import { currentMonth } from '../utils/date';
import { formatMoney } from '../utils/format';

const CARDS = ['income', 'spending', 'leftover'] as const;

export function DashboardPage() {
  const { t, i18n } = useTranslation();
  const [month, setMonth] = useState(currentMonth);
  const dashboard = useDashboard(month);
  const { data } = dashboard;

  return (
    <Stack spacing={2}>
      <PageTitle title={t('common:nav.dashboard')} />
      <Box>
        <MonthNavigator month={month} onChange={setMonth} />
      </Box>
      {dashboard.error && <Alert severity="error">{dashboard.error.message}</Alert>}
      {dashboard.isFetching && <LinearProgress aria-label={t('common:loading')} />}
      {data && (
        <>
          <Box data-testid="dashboard-cards" sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: 'repeat(3, 1fr)' }, gap: 1 }}>
            {CARDS.map((total) => (
              <Card key={total} variant="outlined">
                <CardContent sx={{ '&:last-child': { pb: 2 } }}>
                  <Typography variant="body2" color="text.secondary">
                    {t(`common:summary.${total}`)}
                  </Typography>
                  <Typography variant="h5" component="p" sx={{ overflowWrap: 'anywhere' }}>
                    {formatMoney(data.summary[total], i18n.language)}
                  </Typography>
                </CardContent>
              </Card>
            ))}
          </Box>
          <Box sx={{ display: 'grid', gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: 'repeat(2, minmax(0, 1fr))' }, gap: 1 }}>
            <Card variant="outlined">
              <CardContent>
                <Typography variant="h6" component="h2">
                  {t('common:dashboard.pie')}
                </Typography>
                {data.pie.length ? (
                  <SpendingPie slices={data.pie} label={t('common:dashboard.pie')} />
                ) : (
                  <Typography color="text.secondary">{t('common:dashboard.empty')}</Typography>
                )}
              </CardContent>
            </Card>
            <Card variant="outlined">
              <CardContent>
                <Typography variant="h6" component="h2">
                  {t('common:dashboard.bars')}
                </Typography>
                <MonthBars bars={data.bars} label={t('common:dashboard.bars')} />
              </CardContent>
            </Card>
          </Box>
        </>
      )}
    </Stack>
  );
}
