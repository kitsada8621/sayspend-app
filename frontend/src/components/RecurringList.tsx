import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import IconButton from '@mui/material/IconButton';
import LinearProgress from '@mui/material/LinearProgress';
import List from '@mui/material/List';
import Stack from '@mui/material/Stack';
import Switch from '@mui/material/Switch';
import Typography from '@mui/material/Typography';
import { Check, Pause, Pencil, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useRecurring, useSetRecurringActive } from '../hooks/useRecurring';
import type { Recurring, RecurringKind } from '../types/recurring';
import { formatMoney } from '../utils/format';
import { DeleteRecurringDialog } from './DeleteRecurringDialog';
import { DetailList, DetailRow } from './DetailList';
import { EmptyCard } from './EmptyCard';
import { Pager } from './Pager';
import { RecurringFormDialog } from './RecurringFormDialog';
import { StatusPill } from './StatusPill';

const PAGE_SIZE = 20;

export function RecurringList({ kind }: { kind: RecurringKind }) {
  const { t, i18n } = useTranslation();
  // Counted from 0, as MUI does.
  const [page, setPage] = useState(0);
  const list = useRecurring(kind, page + 1, PAGE_SIZE);
  const setActive = useSetRecurringActive(kind);
  // Every opening of the form gets a new number, which is its key.
  const [opening, setOpening] = useState(0);
  const [editing, setEditing] = useState(false);
  const [deleting, setDeleting] = useState(false);
  // Null while adding a new one.
  const [target, setTarget] = useState<Recurring | null>(null);

  // The last item of the last page was deleted.
  if (page > 0 && !list.isPlaceholderData && list.data?.items.length === 0) setPage(page - 1);

  function openForm(item: Recurring | null) {
    setTarget(item);
    setOpening((current) => current + 1);
    setEditing(true);
  }

  const error = list.error ?? setActive.error;

  return (
    <Stack spacing={2} sx={{ alignItems: 'flex-start' }}>
      <Button variant="contained" color="accent" startIcon={<Plus />} onClick={() => openForm(null)} sx={{ alignSelf: 'flex-end' }}>
        {t(`common:${kind}.add`)}
      </Button>
      {error && <Alert severity="error">{error.message}</Alert>}
      {list.isPending && <LinearProgress aria-label={t('common:loading')} sx={{ alignSelf: 'stretch' }} />}
      {list.data?.totalItems === 0 && <EmptyCard message={t(`common:${kind}.empty`)} />}
      {!!list.data?.totalItems && (
        <List
          disablePadding
          sx={{
            alignSelf: 'stretch',
            display: 'grid',
            gap: 2,
            // One column on a phone, more as the screen allows.
            gridTemplateColumns: { xs: 'minmax(0, 1fr)', sm: 'repeat(2, minmax(0, 1fr))', lg: 'repeat(3, minmax(0, 1fr))' },
          }}
        >
          {list.data.items.map((item) => (
            <Card key={item.id} component="li" sx={{ display: 'flex', flexDirection: 'column' }}>
              <CardContent sx={{ flexGrow: 1, display: 'flex', flexDirection: 'column', '&:last-child': { pb: 1 } }}>
                <Stack direction="row" spacing={1} sx={{ justifyContent: 'space-between', alignItems: 'flex-start', mb: 1 }}>
                  <Typography component="h2" sx={{ fontSize: 14, fontWeight: 700, overflowWrap: 'anywhere' }}>
                    {item.name}
                  </Typography>
                  <StatusPill
                    muted={!item.active}
                    icon={item.active ? Check : Pause}
                    label={t(item.active ? 'common:recurring.statusOn' : 'common:recurring.statusOff')}
                  />
                </Stack>
                <Box sx={{ flexGrow: 1 }}>
                  <DetailList>
                    <DetailRow label={t('common:recurring.amount')}>{formatMoney(item.amount, i18n.language)}</DetailRow>
                    {item.category && <DetailRow label={t('common:expense.category')}>{item.category.name}</DetailRow>}
                    {item.paymentMethod && <DetailRow label={t('common:expense.paymentMethod')}>{item.paymentMethod.name}</DetailRow>}
                    {item.installmentsRemaining !== undefined && (
                      <DetailRow label={t('common:recurring.installments')}>
                        {t('common:recurring.installmentsLeft', { left: item.installmentsRemaining })}
                      </DetailRow>
                    )}
                  </DetailList>
                </Box>
                <Stack direction="row" sx={{ alignItems: 'center' }}>
                  <Switch
                    checked={item.active}
                    disabled={setActive.isPending}
                    onChange={(_, active) => setActive.mutate({ id: item.id, active })}
                    slotProps={{ input: { 'aria-label': t('common:recurring.active', { name: item.name }) } }}
                  />
                  <IconButton
                    aria-label={t('common:recurring.edit', { name: item.name })}
                    onClick={() => openForm(item)}
                    sx={{ ml: 'auto' }}
                  >
                    <Pencil />
                  </IconButton>
                  <IconButton
                    color="error"
                    aria-label={t('common:recurring.delete', { name: item.name })}
                    onClick={() => {
                      setTarget(item);
                      setDeleting(true);
                    }}
                  >
                    <Trash2 />
                  </IconButton>
                </Stack>
              </CardContent>
            </Card>
          ))}
        </List>
      )}
      {!!list.data && list.data.totalItems > PAGE_SIZE && (
        <Pager page={page} pageSize={PAGE_SIZE} totalItems={list.data.totalItems} onChange={setPage} sx={{ alignSelf: 'stretch' }} />
      )}
      <RecurringFormDialog key={opening} kind={kind} open={editing} item={target} onClose={() => setEditing(false)} />
      <DeleteRecurringDialog kind={kind} open={deleting} item={target} onClose={() => setDeleting(false)} />
    </Stack>
  );
}
