import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import IconButton from '@mui/material/IconButton';
import LinearProgress from '@mui/material/LinearProgress';
import List from '@mui/material/List';
import ListItem from '@mui/material/ListItem';
import ListItemText from '@mui/material/ListItemText';
import Stack from '@mui/material/Stack';
import Switch from '@mui/material/Switch';
import Typography from '@mui/material/Typography';
import { Pencil, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useRecurring, useSetRecurringActive } from '../hooks/useRecurring';
import type { Recurring, RecurringKind } from '../types/recurring';
import { formatMoney } from '../utils/format';
import { DeleteRecurringDialog } from './DeleteRecurringDialog';
import { Pager } from './Pager';
import { RecurringFormDialog } from './RecurringFormDialog';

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
      <Button variant="contained" color="accent" startIcon={<Plus />} onClick={() => openForm(null)}>
        {t(`common:${kind}.add`)}
      </Button>
      {error && <Alert severity="error">{error.message}</Alert>}
      {list.isPending && <LinearProgress aria-label={t('common:loading')} sx={{ alignSelf: 'stretch' }} />}
      {list.data?.totalItems === 0 && <Typography color="text.secondary">{t(`common:${kind}.empty`)}</Typography>}
      {!!list.data?.totalItems && (
        <List sx={{ alignSelf: 'stretch' }}>
          {list.data.items.map((item) => (
            <ListItem key={item.id} divider disableGutters sx={{ flexWrap: 'wrap' }}>
              <ListItemText
                primary={item.name}
                secondary={[
                  formatMoney(item.amount, i18n.language),
                  item.installmentsRemaining !== undefined &&
                    t('common:recurring.installmentsLeft', { left: item.installmentsRemaining }),
                ]
                  .filter(Boolean)
                  .join(' · ')}
                sx={{ overflowWrap: 'anywhere', flexBasis: 160 }}
              />
              <Switch
                checked={item.active}
                disabled={setActive.isPending}
                onChange={(_, active) => setActive.mutate({ id: item.id, active })}
                slotProps={{ input: { 'aria-label': t('common:recurring.active', { name: item.name }) } }}
              />
              <IconButton aria-label={t('common:recurring.edit', { name: item.name })} onClick={() => openForm(item)}>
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
            </ListItem>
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
