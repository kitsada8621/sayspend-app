import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { useRemoveLabel } from '../hooks/useLabels';
import type { Label, LabelKind } from '../types/label';

interface Props {
  open: boolean;
  kind: LabelKind;
  // Kept after closing, so that the text stays during the closing animation.
  label: Label | null;
  onClose: () => void;
}

export function DeleteLabelDialog({ open, kind, label, onClose }: Props) {
  const { t } = useTranslation();
  const titleId = useId();
  const remove = useRemoveLabel(kind);

  return (
    <Dialog
      open={open}
      onClose={() => !remove.isPending && onClose()}
      aria-labelledby={titleId}
      fullWidth
      maxWidth="xs"
      slotProps={{ transition: { onExited: () => remove.reset() } }}
    >
      <DialogTitle id={titleId}>{t(`common:labels.${kind}.deleteTitle`)}</DialogTitle>
      <DialogContent>
        {remove.error && (
          <Alert severity="error" sx={{ mb: 2 }}>
            {remove.error.message}
          </Alert>
        )}
        <DialogContentText sx={{ overflowWrap: 'anywhere' }}>
          {t(`common:labels.${kind}.deleteWarning`, { name: label?.name })}
        </DialogContentText>
      </DialogContent>
      <DialogActions>
        <Button color="inherit" disabled={remove.isPending} onClick={onClose}>
          {t('common:labels.cancel')}
        </Button>
        <Button
          variant="contained"
          color="error"
          loading={remove.isPending}
          onClick={() => label && remove.mutate(label.id, { onSuccess: onClose })}
        >
          {t('common:labels.confirmDelete')}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
