import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { useRemoveRecurring } from '../hooks/useRecurring';
import type { Recurring, RecurringKind } from '../types/recurring';

interface Props {
  kind: RecurringKind;
  open: boolean;
  // Kept after closing, so that the text stays during the closing animation.
  item: Recurring | null;
  onClose: () => void;
}

export function DeleteRecurringDialog({ kind, open, item, onClose }: Props) {
  const { t } = useTranslation();
  const titleId = useId();
  const remove = useRemoveRecurring(kind);

  return (
    <Dialog
      open={open}
      onClose={() => !remove.isPending && onClose()}
      aria-labelledby={titleId}
      fullWidth
      maxWidth="xs"
      slotProps={{ transition: { onExited: () => remove.reset() } }}
    >
      <DialogTitle id={titleId}>{t(`common:${kind}.deleteTitle`)}</DialogTitle>
      <DialogContent>
        {remove.error && (
          <Alert severity="error" sx={{ mb: 2 }}>
            {remove.error.message}
          </Alert>
        )}
        <DialogContentText sx={{ overflowWrap: 'anywhere' }}>
          {t(`common:${kind}.deleteWarning`, { name: item?.name })}
        </DialogContentText>
      </DialogContent>
      <DialogActions>
        <Button color="inherit" disabled={remove.isPending} onClick={onClose}>
          {t('common:recurring.cancel')}
        </Button>
        <Button
          variant="contained"
          color="error"
          loading={remove.isPending}
          onClick={() => item && remove.mutate(item.id, { onSuccess: onClose })}
        >
          {t('common:recurring.confirmDelete')}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
