import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { useRemoveIncome } from '../hooks/useIncomes';
import type { Income } from '../types/income';

interface Props {
  open: boolean;
  // Kept after closing, so that the text stays during the closing animation.
  income: Income | null;
  onClose: () => void;
}

export function DeleteIncomeDialog({ open, income, onClose }: Props) {
  const { t } = useTranslation();
  const titleId = useId();
  const remove = useRemoveIncome();

  return (
    <Dialog
      open={open}
      onClose={() => !remove.isPending && onClose()}
      aria-labelledby={titleId}
      fullWidth
      maxWidth="xs"
      slotProps={{ transition: { onExited: () => remove.reset() } }}
    >
      <DialogTitle id={titleId}>{t('common:income.deleteTitle')}</DialogTitle>
      <DialogContent>
        {remove.error && (
          <Alert severity="error" sx={{ mb: 2 }}>
            {remove.error.message}
          </Alert>
        )}
        <DialogContentText sx={{ overflowWrap: 'anywhere' }}>
          {t('common:income.deleteWarning', { name: income?.name })}
        </DialogContentText>
      </DialogContent>
      <DialogActions>
        <Button color="inherit" disabled={remove.isPending} onClick={onClose}>
          {t('common:income.cancel')}
        </Button>
        <Button
          variant="contained"
          color="error"
          loading={remove.isPending}
          onClick={() => income && remove.mutate(income.id, { onSuccess: onClose })}
        >
          {t('common:income.confirmDelete')}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
