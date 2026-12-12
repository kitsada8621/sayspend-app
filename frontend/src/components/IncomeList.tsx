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
import { useIncomes, useSetIncomeActive } from '../hooks/useIncomes';
import type { Income } from '../types/income';
import { formatMoney } from '../utils/format';
import { DeleteIncomeDialog } from './DeleteIncomeDialog';
import { IncomeFormDialog } from './IncomeFormDialog';
import { Pager } from './Pager';

const PAGE_SIZE = 20;

export function IncomeList() {
  const { t, i18n } = useTranslation();
  // Counted from 0, as MUI does.
  const [page, setPage] = useState(0);
  const list = useIncomes(page + 1, PAGE_SIZE);
  const setActive = useSetIncomeActive();
  // Every opening of the form gets a new number, which is its key.
  const [opening, setOpening] = useState(0);
  const [editing, setEditing] = useState(false);
  const [deleting, setDeleting] = useState(false);
  // Null while adding a new one.
  const [target, setTarget] = useState<Income | null>(null);

  // The last item of the last page was deleted.
  if (page > 0 && !list.isPlaceholderData && list.data?.incomes.length === 0) setPage(page - 1);

  function openForm(income: Income | null) {
    setTarget(income);
    setOpening((current) => current + 1);
    setEditing(true);
  }

  const error = list.error ?? setActive.error;

  return (
    <Stack spacing={2} sx={{ alignItems: 'flex-start' }}>
      <Button variant="contained" color="accent" startIcon={<Plus />} onClick={() => openForm(null)}>
        {t('common:income.add')}
      </Button>
      {error && <Alert severity="error">{error.message}</Alert>}
      {list.isPending && <LinearProgress aria-label={t('common:loading')} sx={{ alignSelf: 'stretch' }} />}
      {list.data?.totalItems === 0 && <Typography color="text.secondary">{t('common:income.empty')}</Typography>}
      {!!list.data?.totalItems && (
        <List sx={{ alignSelf: 'stretch' }}>
          {list.data.incomes.map((income) => (
            <ListItem key={income.id} divider disableGutters sx={{ flexWrap: 'wrap' }}>
              <ListItemText
                primary={income.name}
                secondary={formatMoney(income.amount, i18n.language)}
                sx={{ overflowWrap: 'anywhere', flexBasis: 160 }}
              />
              <Switch
                checked={income.active}
                disabled={setActive.isPending}
                onChange={(_, active) => setActive.mutate({ id: income.id, active })}
                slotProps={{ input: { 'aria-label': t('common:income.active', { name: income.name }) } }}
              />
              <IconButton aria-label={t('common:income.edit', { name: income.name })} onClick={() => openForm(income)}>
                <Pencil />
              </IconButton>
              <IconButton
                color="error"
                aria-label={t('common:income.delete', { name: income.name })}
                onClick={() => {
                  setTarget(income);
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
      <IncomeFormDialog key={opening} open={editing} income={target} onClose={() => setEditing(false)} />
      <DeleteIncomeDialog open={deleting} income={target} onClose={() => setDeleting(false)} />
    </Stack>
  );
}
