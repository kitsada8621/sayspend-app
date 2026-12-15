import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { useRemoveExpense } from '../hooks/useExpenses';
import type { Expense } from '../types/expense';

interface Props {
  open: boolean;
  // Kept after closing, so that the text stays during the closing animation.
  expense: Expense | null;
  onClose: () => void;
}

export function DeleteExpenseDialog({ open, expense, onClose }: Props) {
  const { t } = useTranslation();
  const titleId = useId();
  const remove = useRemoveExpense();

  return (
    <Dialog
      open={open}
      onClose={() => !remove.isPending && onClose()}
      aria-labelledby={titleId}
      fullWidth
      maxWidth="xs"
      slotProps={{ transition: { onExited: () => remove.reset() } }}
    >
      <DialogTitle id={titleId}>{t('common:expense.deleteTitle')}</DialogTitle>
      <DialogContent>
        {remove.error && (
          <Alert severity="error" sx={{ mb: 2 }}>
            {remove.error.message}
          </Alert>
        )}
        <DialogContentText sx={{ overflowWrap: 'anywhere' }}>
          {t('common:expense.deleteWarning', { name: expense?.name })}
        </DialogContentText>
      </DialogContent>
      <DialogActions>
        <Button color="inherit" disabled={remove.isPending} onClick={onClose}>
          {t('common:expense.cancel')}
        </Button>
        <Button
          variant="contained"
          color="error"
          loading={remove.isPending}
          onClick={() => expense && remove.mutate(expense.id, { onSuccess: onClose })}
        >
          {t('common:expense.confirmDelete')}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
