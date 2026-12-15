import Dialog from '@mui/material/Dialog';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { useInviteUser } from '../hooks/useUsers';
import { EmailForm } from './EmailForm';
import { IssuedLinkView } from './IssuedLinkView';

interface Props {
  open: boolean;
  onClose: () => void;
}

export function InviteUserDialog({ open, onClose }: Props) {
  const { t } = useTranslation();
  const titleId = useId();
  const invite = useInviteUser();

  return (
    <Dialog
      open={open}
      // Stays open while saving, and while the link is shown: it cannot be asked for again.
      onClose={() => !invite.isPending && !invite.data && onClose()}
      aria-labelledby={titleId}
      fullWidth
      maxWidth="xs"
      slotProps={{ transition: { onExited: () => invite.reset() } }}
    >
      {invite.data ? (
        <IssuedLinkView titleId={titleId} title={t('common:users.invitedTitle')} issued={invite.data} onClose={onClose} />
      ) : (
        <EmailForm
          titleId={titleId}
          title={t('common:users.inviteTitle')}
          submitLabel={t('common:users.sendInvite')}
          mutation={invite}
          onClose={onClose}
        />
      )}
    </Dialog>
  );
}
