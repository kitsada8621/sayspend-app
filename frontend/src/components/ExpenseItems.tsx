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

// The name, with the note under it.
function Title({ expense }: { expense: Expense }) {
  return (
    <Box sx={{ overflowWrap: 'anywhere' }}>
      <Typography>{expense.name}</Typography>
      {expense.note && (
        <Typography variant="body2" color="text.secondary" sx={{ whiteSpace: 'pre-line' }}>
          {expense.note}
        </Typography>
      )}
    </Box>
  );
}

function PaidChip({ paid }: { paid: boolean }) {
  const { t } = useTranslation();
  return <Chip size="small" variant={paid ? 'filled' : 'outlined'} label={t(paid ? 'common:expense.paid' : 'common:expense.unpaid')} />;
}

export function ExpenseTable({ expenses, onEdit, onDelete }: Props) {
  const { t, i18n } = useTranslation();

  return (
    <TableContainer>
      <Table size="small">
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
                <Chip size="small" color="secondary" label={expense.paymentMethod?.name ?? t('common:expense.noPaymentMethod')} />
              </TableCell>
              <TableCell>
                <PaidChip paid={expense.paid} />
              </TableCell>
              <TableCell align="right" sx={{ whiteSpace: 'nowrap' }}>
                {formatMoney(expense.amount, i18n.language)}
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
            <Card key={expense.id} variant="outlined">
              <CardContent sx={{ '&:last-child': { pb: 1 } }}>
                <Stack direction="row" spacing={1} sx={{ justifyContent: 'space-between' }}>
                  <Title expense={expense} />
                  <Typography sx={{ whiteSpace: 'nowrap' }}>{formatMoney(expense.amount, i18n.language)}</Typography>
                </Stack>
                <Stack direction="row" useFlexGap spacing={1} sx={{ flexWrap: 'wrap', alignItems: 'center', mt: 1 }}>
                  <Typography variant="body2" color="text.secondary">
                    {expense.category?.name ?? t('common:expense.noCategory')}
                  </Typography>
                  <Chip size="small" color="secondary" label={expense.paymentMethod?.name ?? t('common:expense.noPaymentMethod')} />
                  <PaidChip paid={expense.paid} />
                  <Box sx={{ ml: 'auto' }}>
                    <Actions expense={expense} onEdit={onEdit} onDelete={onDelete} />
                  </Box>
                </Stack>
              </CardContent>
            </Card>
          ))}
        </Stack>
      ))}
    </Stack>
  );
}
