import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { useRemoveConversation } from '../hooks/useChat';
import type { Conversation } from '../types/chat';

interface Props {
  open: boolean;
  // Kept after closing, so that the text stays during the closing animation.
  conversation: Conversation | null;
  onClose: () => void;
  onDeleted: (id: string) => void;
}

export function DeleteConversationDialog({ open, conversation, onClose, onDeleted }: Props) {
  const { t } = useTranslation();
  const titleId = useId();
  const remove = useRemoveConversation();

  return (
    <Dialog
      open={open}
      onClose={() => !remove.isPending && onClose()}
      aria-labelledby={titleId}
      fullWidth
      maxWidth="xs"
      slotProps={{ transition: { onExited: () => remove.reset() } }}
    >
      <DialogTitle id={titleId}>{t('common:chat.deleteTitle')}</DialogTitle>
      <DialogContent>
        {remove.error && (
          <Alert severity="error" sx={{ mb: 2 }}>
            {remove.error.message}
          </Alert>
        )}
        <DialogContentText sx={{ overflowWrap: 'anywhere' }}>
          {t('common:chat.deleteWarning', { title: conversation?.title ?? t('common:chat.newChat') })}
        </DialogContentText>
      </DialogContent>
      <DialogActions>
        <Button color="inherit" disabled={remove.isPending} onClick={onClose}>
          {t('common:chat.cancel')}
        </Button>
        <Button
          variant="contained"
          color="error"
          loading={remove.isPending}
          onClick={() =>
            conversation &&
            remove.mutate(conversation.id, {
              onSuccess: () => {
                onClose();
                onDeleted(conversation.id);
              },
            })
          }
        >
          {t('common:chat.delete')}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
