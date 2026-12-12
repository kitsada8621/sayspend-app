import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import TextField from '@mui/material/TextField';
import { useId, useState, type SyntheticEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { useRenameConversation } from '../hooks/useChat';
import type { Conversation } from '../types/chat';
import { lengthOf } from '../utils/lengthOf';

// The API contract's limit, in characters.
const MAX_LENGTH = 100;

interface Props {
  open: boolean;
  conversation: Conversation | null;
  onClose: () => void;
}

// The history remounts it for every opening, so what was typed last time needs no reset.
export function RenameConversationDialog({ open, conversation, onClose }: Props) {
  const { t } = useTranslation();
  const titleId = useId();
  const rename = useRenameConversation();
  const [title, setTitle] = useState(conversation?.title ?? '');
  const [submitted, setSubmitted] = useState(false);
  const length = lengthOf(title.trim());
  const problem = length === 0 ? 'common:chat.error.required' : length > MAX_LENGTH ? 'common:chat.error.tooLong' : null;
  const message = submitted && problem ? t(problem) : rename.fieldErrors.get('title');

  function submit(event: SyntheticEvent) {
    event.preventDefault();
    setSubmitted(true);
    if (!problem && conversation) rename.mutate({ id: conversation.id, title }, { onSuccess: onClose });
  }

  return (
    <Dialog open={open} onClose={() => !rename.isPending && onClose()} aria-labelledby={titleId} fullWidth maxWidth="xs">
      <form noValidate onSubmit={submit}>
        <DialogTitle id={titleId}>{t('common:chat.rename')}</DialogTitle>
        <DialogContent>
          {rename.error && rename.fieldErrors.size === 0 && (
            <Alert severity="error" sx={{ mb: 2 }}>
              {rename.error.message}
            </Alert>
          )}
          <TextField
            fullWidth
            autoFocus
            margin="dense"
            label={t('common:chat.titleLabel')}
            value={title}
            onChange={(event) => setTitle(event.target.value)}
            error={!!message}
            helperText={message}
          />
        </DialogContent>
        <DialogActions>
          <Button color="inherit" disabled={rename.isPending} onClick={onClose}>
            {t('common:chat.cancel')}
          </Button>
          <Button type="submit" variant="contained" color="accent" loading={rename.isPending}>
            {t('common:chat.save')}
          </Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}
