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
      <Card sx={{ p: 0.5, alignSelf: 'flex-start' }}>
        <MonthNavigator month={month} onChange={setMonth} />
      </Card>
      {dashboard.error && <Alert severity="error">{dashboard.error.message}</Alert>}
      {dashboard.isFetching && <LinearProgress aria-label={t('common:loading')} />}
      {data && (
        <>
          <Box data-testid="dashboard-cards" sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: 'repeat(3, 1fr)' }, gap: 1 }}>
            {CARDS.map((total) => (
              <Card key={total}>
                <CardContent sx={{ '&:last-child': { pb: 2 } }}>
                  <Typography variant="body2" sx={{ color: 'text.secondary' }}>
                    {t(`common:summary.${total}`)}
                  </Typography>
                  {/* Spending is money going out, shown in the danger color. */}
                  <Typography
                    variant="h5"
                    component="p"
                    sx={{ fontWeight: 700, overflowWrap: 'anywhere', color: total === 'spending' ? 'error.main' : undefined }}
                  >
                    {formatMoney(data.summary[total], i18n.language)}
                  </Typography>
                </CardContent>
              </Card>
            ))}
          </Box>
          <Box sx={{ display: 'grid', gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: 'repeat(2, minmax(0, 1fr))' }, gap: 1 }}>
            <Card>
              <CardContent>
                <Typography component="h2" sx={{ fontSize: 14, fontWeight: 700, mb: 1 }}>
                  {t('common:dashboard.pie')}
                </Typography>
                {data.pie.length ? (
                  <SpendingPie slices={data.pie} label={t('common:dashboard.pie')} />
                ) : (
                  <Typography sx={{ color: 'text.secondary' }}>{t('common:dashboard.empty')}</Typography>
                )}
              </CardContent>
            </Card>
            <Card>
              <CardContent>
                <Typography component="h2" sx={{ fontSize: 14, fontWeight: 700, mb: 1 }}>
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
