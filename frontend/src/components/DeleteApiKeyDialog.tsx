import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { useRemoveLlmApiKey } from '../hooks/useLlm';

export function DeleteApiKeyDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
  const { t } = useTranslation();
  const titleId = useId();
  const remove = useRemoveLlmApiKey();

  return (
    <Dialog
      open={open}
      onClose={() => !remove.isPending && onClose()}
      aria-labelledby={titleId}
      fullWidth
      maxWidth="xs"
      slotProps={{ transition: { onExited: () => remove.reset() } }}
    >
      <DialogTitle id={titleId}>{t('common:llm.deleteTitle')}</DialogTitle>
      <DialogContent>
        {remove.error && (
          <Alert severity="error" sx={{ mb: 2 }}>
            {remove.error.message}
          </Alert>
        )}
        <DialogContentText>{t('common:llm.deleteWarning')}</DialogContentText>
      </DialogContent>
      <DialogActions>
        <Button color="inherit" disabled={remove.isPending} onClick={onClose}>
          {t('common:llm.cancel')}
        </Button>
        <Button
          variant="contained"
          color="error"
          loading={remove.isPending}
          onClick={() => remove.mutate(undefined, { onSuccess: onClose })}
        >
          {t('common:llm.confirmDelete')}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
