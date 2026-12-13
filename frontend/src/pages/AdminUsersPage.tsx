import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import LinearProgress from '@mui/material/LinearProgress';
import Stack from '@mui/material/Stack';
import { Mail, UserPlus } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { CreateUserDialog } from '../components/CreateUserDialog';
import { DeleteUserDialog } from '../components/DeleteUserDialog';
import { InviteUserDialog } from '../components/InviteUserDialog';
import { Pager } from '../components/Pager';
import { ResetPasswordDialog } from '../components/ResetPasswordDialog';
import { UserCard } from '../components/UserCard';
import { useSession } from '../hooks/useSession';
import { useSetUserStatus, useUsers } from '../hooks/useUsers';
import type { User } from '../types/auth';

const PAGE_SIZE = 20;

export function AdminUsersPage() {
  const { t } = useTranslation();
  const session = useSession();
  const myId = session.status === 'authenticated' ? session.user.id : undefined;
  // Counted from 0, as MUI does.
  const [page, setPage] = useState(0);
  const list = useUsers(page + 1, PAGE_SIZE);
  const setStatus = useSetUserStatus();
  const [creating, setCreating] = useState(false);
  const [inviting, setInviting] = useState(false);
  const [resetting, setResetting] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [target, setTarget] = useState<User | null>(null);

  // The last User of the last page was deleted.
  if (page > 0 && !list.isPlaceholderData && list.data?.users.length === 0) setPage(page - 1);

  const error = list.error ?? setStatus.error;

  return (
    <Stack spacing={2}>
      <Stack direction="row" sx={{ justifyContent: 'flex-end', flexWrap: 'wrap', gap: 1 }}>
        <Button
          variant="outlined"
          startIcon={<Mail />}
          onClick={() => {
            setStatus.reset();
            setInviting(true);
          }}
        >
          {t('common:users.invite')}
        </Button>
        <Button
          variant="contained"
          color="accent"
          startIcon={<UserPlus />}
          onClick={() => {
            setStatus.reset();
            setCreating(true);
          }}
        >
          {t('common:users.create')}
        </Button>
      </Stack>
      {error && <Alert severity="error">{error.message}</Alert>}
      {list.isPending && <LinearProgress aria-label={t('common:loading')} />}
      {list.data && (
        <>
          <Box
            sx={{
              display: 'grid',
              gridTemplateColumns: { xs: 'minmax(0, 1fr)', sm: 'repeat(auto-fill, minmax(320px, 1fr))' },
              gap: 1,
            }}
          >
            {list.data.users.map((user) => (
              <UserCard
                key={user.id}
                user={user}
                actions={
                  // Nobody can deactivate or delete their own account.
                  user.id !== myId && (
                    <>
                      {user.status !== 'invited' && (
                        <Button
                          color="inherit"
                          disabled={setStatus.isPending}
                          onClick={() =>
                            setStatus.mutate({
                              id: user.id,
                              status: user.status === 'active' ? 'deactivated' : 'active',
                            })
                          }
                        >
                          {t(user.status === 'active' ? 'common:users.deactivate' : 'common:users.reactivate')}
                        </Button>
                      )}
                      {user.status === 'active' && (
                        <Button
                          color="inherit"
                          onClick={() => {
                            setStatus.reset();
                            setTarget(user);
                            setResetting(true);
                          }}
                        >
                          {t('common:users.resetPassword')}
                        </Button>
                      )}
                      <Button
                        color="error"
                        onClick={() => {
                          setStatus.reset();
                          setTarget(user);
                          setDeleting(true);
                        }}
                      >
                        {t('common:users.remove')}
                      </Button>
                    </>
                  )
                }
              />
            ))}
          </Box>
          <Pager
            page={page}
            pageSize={PAGE_SIZE}
            totalItems={list.data.totalItems}
            onChange={(next) => {
              setStatus.reset();
              setPage(next);
            }}
          />
        </>
      )}
      <CreateUserDialog open={creating} onClose={() => setCreating(false)} />
      <InviteUserDialog open={inviting} onClose={() => setInviting(false)} />
      <ResetPasswordDialog open={resetting} user={target} onClose={() => setResetting(false)} />
      <DeleteUserDialog open={deleting} user={target} onClose={() => setDeleting(false)} />
    </Stack>
  );
}
