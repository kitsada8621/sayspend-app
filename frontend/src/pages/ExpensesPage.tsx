import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import LinearProgress from '@mui/material/LinearProgress';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import { Plus } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { DeleteExpenseDialog } from '../components/DeleteExpenseDialog';
import { ExpenseFilters } from '../components/ExpenseFilters';
import { ExpenseFormDialog } from '../components/ExpenseFormDialog';
import { ExpenseCards, ExpenseTable } from '../components/ExpenseItems';
import { MonthNavigator } from '../components/MonthNavigator';
import { MonthSummaryRow } from '../components/MonthSummaryRow';
import { OccurrenceChecklist } from '../components/OccurrenceChecklist';
import { Pager } from '../components/Pager';
import { useExpenses } from '../hooks/useExpenses';
import { useIsPhone } from '../hooks/useIsPhone';
import { useAllLabels } from '../hooks/useLabels';
import type { Expense, ExpenseFilter } from '../types/expense';
import { currentMonth } from '../utils/date';
import { formatMoney } from '../utils/format';

const PAGE_SIZE = 20;
const NO_FILTERS: Omit<ExpenseFilter, 'month'> = { from: '', to: '', categoryIds: [], paymentMethodIds: [], paid: '' };

export function ExpensesPage() {
  const { t, i18n } = useTranslation();
  const isPhone = useIsPhone();
  const [filter, setFilter] = useState<ExpenseFilter>(() => ({ month: currentMonth(), ...NO_FILTERS }));
  // Counted from 0, as MUI does.
  const [page, setPage] = useState(0);
  const list = useExpenses(filter, page + 1, PAGE_SIZE);
  const categories = useAllLabels('category');
  const paymentMethods = useAllLabels('paymentMethod');

  // Every opening of the form gets a new number, which is its key.
  const [opening, setOpening] = useState(0);
  const [editing, setEditing] = useState(false);
  const [deleting, setDeleting] = useState(false);
  // Null while adding a new one.
  const [target, setTarget] = useState<Expense | null>(null);

  // The last item of the last page was deleted.
  if (page > 0 && !list.isPlaceholderData && list.data?.expenses.length === 0) setPage(page - 1);

  function change(changes: Partial<ExpenseFilter>) {
    setFilter((current) => ({ ...current, ...changes }));
    setPage(0);
  }

  function openForm(expense: Expense | null) {
    setTarget(expense);
    setOpening((current) => current + 1);
    setEditing(true);
  }

  const hasRange = !!(filter.from || filter.to);
  const filtered = hasRange || !!(filter.categoryIds.length || filter.paymentMethodIds.length || filter.paid);
  const Items = isPhone ? ExpenseCards : ExpenseTable;

  return (
    <Stack spacing={2}>
      <Stack direction="row" useFlexGap spacing={2} sx={{ flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between' }}>
        <Card sx={{ p: 0.5 }}>
          <MonthNavigator
            month={filter.month}
            label={hasRange ? t('common:month.range') : undefined}
            // Picking a Month ends a range.
            onChange={(month) => change({ month, from: '', to: '' })}
          />
        </Card>
        <Button variant="contained" color="accent" startIcon={<Plus />} onClick={() => openForm(null)}>
          {t('common:expense.add')}
        </Button>
      </Stack>
      {/* A date range is not a Month, so there is nothing to sum up. */}
      {!hasRange && <MonthSummaryRow month={filter.month} />}
      {!hasRange && <OccurrenceChecklist key={filter.month} month={filter.month} />}
      <Card>
        <CardContent sx={{ '&:last-child': { pb: 2 } }}>
          <ExpenseFilters
            filter={filter}
            categories={categories.data ?? []}
            paymentMethods={paymentMethods.data ?? []}
            errors={list.fieldErrors}
            filtered={filtered}
            onChange={change}
            onClear={() => change(NO_FILTERS)}
          />
          {list.data && (
            <Box
              data-testid="expense-total"
              sx={{
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'baseline',
                gap: 1.5,
                mt: 2,
                pt: 1.5,
                borderTop: 1,
                borderColor: 'divider',
              }}
            >
              <Box>
                <Typography sx={{ fontWeight: 600 }}>
                  {t(filtered ? 'common:expense.totalFiltered' : 'common:expense.totalMonth')}
                </Typography>
                <Typography variant="body2" color="text.secondary">
                  {t('common:expense.count', { count: list.data.totalItems })}
                </Typography>
              </Box>
              <Typography variant="h6" component="p" sx={{ overflowWrap: 'anywhere', fontWeight: 700, fontVariantNumeric: 'tabular-nums' }}>
                {formatMoney(list.data.totalAmount, i18n.language)}
              </Typography>
            </Box>
          )}
        </CardContent>
      </Card>
      {[list, categories, paymentMethods].map(
        ({ error }, index) =>
          error && (
            <Alert key={index} severity="error">
              {error.message}
            </Alert>
          ),
      )}
      {list.isFetching && <LinearProgress aria-label={t('common:loading')} />}
      {list.data?.totalItems === 0 && <Typography color="text.secondary">{t('common:expense.empty')}</Typography>}
      {!!list.data?.expenses.length && (
        <Items
          expenses={list.data.expenses}
          onEdit={openForm}
          onDelete={(expense) => {
            setTarget(expense);
            setDeleting(true);
          }}
        />
      )}
      {!!list.data && list.data.totalItems > PAGE_SIZE && (
        <Pager page={page} pageSize={PAGE_SIZE} totalItems={list.data.totalItems} onChange={setPage} />
      )}
      <ExpenseFormDialog
        key={opening}
        open={editing}
        expense={target}
        categories={categories.data ?? []}
        paymentMethods={paymentMethods.data ?? []}
        onClose={() => setEditing(false)}
      />
      <DeleteExpenseDialog open={deleting} expense={target} onClose={() => setDeleting(false)} />
    </Stack>
  );
}
