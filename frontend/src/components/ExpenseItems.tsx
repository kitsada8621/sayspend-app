import Box from '@mui/material/Box';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Chip from '@mui/material/Chip';
import IconButton from '@mui/material/IconButton';
import Stack from '@mui/material/Stack';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import Typography from '@mui/material/Typography';
import { Pencil, Trash2 } from 'lucide-react';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import type { Expense } from '../types/expense';
import { formatDay, formatMoney } from '../utils/format';
import { DetailList, DetailRow } from './DetailList';
import { PaidPill } from './PaidPill';

interface Props {
  expenses: Expense[];
  onEdit: (expense: Expense) => void;
  onDelete: (expense: Expense) => void;
}

function Actions({ expense, onEdit, onDelete }: Omit<Props, 'expenses'> & { expense: Expense }) {
  const { t } = useTranslation();

  return (
    <Box sx={{ whiteSpace: 'nowrap' }}>
      <IconButton aria-label={t('common:expense.edit', { name: expense.name })} onClick={() => onEdit(expense)}>
        <Pencil />
      </IconButton>
      <IconButton color="error" aria-label={t('common:expense.delete', { name: expense.name })} onClick={() => onDelete(expense)}>
        <Trash2 />
      </IconButton>
    </Box>
  );
}

// The name, with the tag of a Fixed cost and the note under it.
function Title({ expense }: { expense: Expense }) {
  const { t } = useTranslation();
  return (
    <Box sx={{ overflowWrap: 'anywhere' }}>
      <Typography>
        {expense.name}
        {expense.occurrence && <Chip size="small" variant="outlined" label={t('common:occurrence.tag')} sx={{ ml: 1 }} />}
      </Typography>
      {expense.note && (
        <Typography variant="body2" color="text.secondary" sx={{ whiteSpace: 'pre-line' }}>
          {expense.note}
        </Typography>
      )}
    </Box>
  );
}

// The badge of a Payment Method.
function MethodBadge({ expense }: { expense: Expense }) {
  const { t } = useTranslation();
  return <Chip size="small" color="secondary" label={expense.paymentMethod?.name ?? t('common:expense.noPaymentMethod')} />;
}

// An Expense is money going out, shown in the danger color.
function Amount({ expense }: { expense: Expense }) {
  const { i18n } = useTranslation();
  return (
    <Typography component="span" sx={{ whiteSpace: 'nowrap', fontWeight: 700, color: 'error.main' }}>
      {formatMoney(expense.amount, i18n.language)}
    </Typography>
  );
}

export function ExpenseTable({ expenses, onEdit, onDelete }: Props) {
  const { t, i18n } = useTranslation();

  return (
    <TableContainer component={Card}>
      <Table
        size="small"
        sx={{
          '& th': { color: 'text.secondary', fontSize: 12, fontWeight: 700 },
          '& tbody tr:last-child td': { border: 0 },
        }}
      >
        <TableHead>
          <TableRow>
            <TableCell>{t('common:expense.date')}</TableCell>
            <TableCell>{t('common:expense.name')}</TableCell>
            <TableCell>{t('common:expense.category')}</TableCell>
            <TableCell>{t('common:expense.paymentMethod')}</TableCell>
            <TableCell>{t('common:expense.filter.status')}</TableCell>
            <TableCell align="right">{t('common:expense.amount')}</TableCell>
            <TableCell align="right">{t('common:expense.actions')}</TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {expenses.map((expense) => (
            <TableRow key={expense.id}>
              <TableCell sx={{ whiteSpace: 'nowrap' }}>{formatDay(expense.date, i18n.language)}</TableCell>
              <TableCell>
                <Title expense={expense} />
              </TableCell>
              <TableCell>{expense.category?.name ?? t('common:expense.noCategory')}</TableCell>
              <TableCell>
                <MethodBadge expense={expense} />
              </TableCell>
              <TableCell>
                <PaidPill paid={expense.paid} />
              </TableCell>
              <TableCell align="right">
                <Amount expense={expense} />
              </TableCell>
              <TableCell align="right">
                <Actions expense={expense} onEdit={onEdit} onDelete={onDelete} />
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </TableContainer>
  );
}

/** Cards under a heading per day, for a narrow screen. */
export function ExpenseCards({ expenses, onEdit, onDelete }: Props) {
  const { t, i18n } = useTranslation();
  const id = useId();
  // The list comes newest first, and a Map keeps that order.
  const days = new Map<string, Expense[]>();
  for (const expense of expenses) {
    const day = days.get(expense.date);
    if (day) day.push(expense);
    else days.set(expense.date, [expense]);
  }

  return (
    <Stack spacing={2}>
      {[...days].map(([date, items]) => (
        <Stack key={date} component="section" spacing={1} aria-labelledby={`${id}-${date}`}>
          <Typography id={`${id}-${date}`} variant="subtitle2" component="h2" color="text.secondary">
            {formatDay(date, i18n.language)}
          </Typography>
          {items.map((expense) => (
            <Card key={expense.id} component="article">
              <CardContent sx={{ '&:last-child': { pb: 1 } }}>
                <Stack direction="row" spacing={1} sx={{ justifyContent: 'space-between', mb: 1 }}>
                  <Title expense={expense} />
                  <Amount expense={expense} />
                </Stack>
                <DetailList>
                  <DetailRow label={t('common:expense.category')}>
                    {expense.category?.name ?? t('common:expense.noCategory')}
                  </DetailRow>
                  <DetailRow label={t('common:expense.paymentMethod')}>
                    <MethodBadge expense={expense} />
                  </DetailRow>
                </DetailList>
                <Stack direction="row" spacing={1} sx={{ justifyContent: 'space-between', alignItems: 'center' }}>
                  <PaidPill paid={expense.paid} />
                  <Actions expense={expense} onEdit={onEdit} onDelete={onDelete} />
                </Stack>
              </CardContent>
            </Card>
          ))}
        </Stack>
      ))}
    </Stack>
  );
}
