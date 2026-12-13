import Alert from '@mui/material/Alert';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Checkbox from '@mui/material/Checkbox';
import IconButton from '@mui/material/IconButton';
import LinearProgress from '@mui/material/LinearProgress';
import List from '@mui/material/List';
import ListItem from '@mui/material/ListItem';
import ListItemText from '@mui/material/ListItemText';
import Typography from '@mui/material/Typography';
import { Pencil } from 'lucide-react';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useOccurrences, useSetOccurrence } from '../hooks/useOccurrences';
import type { Occurrence } from '../types/occurrence';
import { formatMoney } from '../utils/format';
import { ActualAmountDialog } from './ActualAmountDialog';
import { PaidPill } from './PaidPill';
import { Pager } from './Pager';

const PAGE_SIZE = 20;

/** The Fixed Costs of a Month, to tick as paid and to give their actual amounts. */
export function OccurrenceChecklist({ month }: { month: string }) {
  const { t, i18n } = useTranslation();
  const titleId = useId();
  // Counted from 0, as MUI does.
  const [page, setPage] = useState(0);
  const list = useOccurrences(month, page + 1, PAGE_SIZE);
  const set = useSetOccurrence();
  // Every opening of the dialog gets a new number, which is its key.
  const [opening, setOpening] = useState(0);
  const [editing, setEditing] = useState(false);
  const [target, setTarget] = useState<Occurrence | null>(null);

  // The last installment of the last page went away.
  if (page > 0 && !list.isPlaceholderData && list.data?.items.length === 0) setPage(page - 1);

  const error = list.error ?? set.error;

  return (
    <Card component="section" aria-labelledby={titleId}>
      <CardContent sx={{ display: 'flex', flexDirection: 'column', gap: 1, '&:last-child': { pb: 1 } }}>
        <Typography id={titleId} component="h2" sx={{ fontSize: 14, fontWeight: 700 }}>
          {t('common:occurrence.title')}
        </Typography>
        {error && <Alert severity="error">{error.message}</Alert>}
        {list.isPending && <LinearProgress aria-label={t('common:loading')} />}
        {list.data?.totalItems === 0 && <Typography color="text.secondary">{t('common:occurrence.empty')}</Typography>}
        {!!list.data?.items.length && (
          <List disablePadding>
            {list.data.items.map((occurrence) => (
              <ListItem key={occurrence.fixedCostId} disableGutters sx={{ gap: 1, '& + li': { borderTop: 1, borderColor: 'divider' } }}>
                <Checkbox
                  checked={occurrence.paid}
                  disabled={set.isPending}
                  onChange={(_, paid) => set.mutate({ fixedCostId: occurrence.fixedCostId, month, changes: { paid } })}
                  slotProps={{ input: { 'aria-label': t('common:occurrence.paid', { name: occurrence.name }) } }}
                />
                <ListItemText
                  primary={occurrence.name}
                  secondary={[
                    formatMoney(occurrence.effectiveAmount, i18n.language),
                    occurrence.actualAmount !== undefined &&
                      t('common:occurrence.estimated', { amount: formatMoney(occurrence.estimatedAmount, i18n.language) }),
                    occurrence.installmentsRemaining !== undefined &&
                      t('common:recurring.installmentsLeft', { left: occurrence.installmentsRemaining }),
                  ]
                    .filter(Boolean)
                    .join(' · ')}
                  sx={{ overflowWrap: 'anywhere' }}
                />
                <PaidPill paid={occurrence.paid} />
                <IconButton
                  aria-label={t('common:occurrence.edit', { name: occurrence.name })}
                  onClick={() => {
                    setTarget(occurrence);
                    setOpening((current) => current + 1);
                    setEditing(true);
                  }}
                >
                  <Pencil />
                </IconButton>
              </ListItem>
            ))}
          </List>
        )}
        {!!list.data && list.data.totalItems > PAGE_SIZE && (
          <Pager page={page} pageSize={PAGE_SIZE} totalItems={list.data.totalItems} onChange={setPage} />
        )}
      </CardContent>
      <ActualAmountDialog key={opening} open={editing} occurrence={target} onClose={() => setEditing(false)} />
    </Card>
  );
}
