import Dialog from '@mui/material/Dialog';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { useCreateUser } from '../hooks/useUsers';
import { EmailForm } from './EmailForm';
import { TemporaryPassword } from './TemporaryPassword';

interface Props {
  open: boolean;
  onClose: () => void;
}

export function CreateUserDialog({ open, onClose }: Props) {
  const { t } = useTranslation();
  const titleId = useId();
  const create = useCreateUser();

  return (
    <Dialog
      open={open}
      // Stays open while saving, and while the password is shown: it cannot be asked for again.
      onClose={() => !create.isPending && !create.data && onClose()}
      aria-labelledby={titleId}
      fullWidth
      maxWidth="xs"
      slotProps={{ transition: { onExited: () => create.reset() } }}
    >
      {create.data ? (
        <TemporaryPassword
          titleId={titleId}
          title={t('common:users.createdTitle')}
          password={create.data.temporaryPassword}
          onClose={onClose}
        />
      ) : (
        <EmailForm
          titleId={titleId}
          title={t('common:users.create')}
          submitLabel={t('common:users.save')}
          mutation={create}
          onClose={onClose}
        />
      )}
    </Dialog>
  );
}
