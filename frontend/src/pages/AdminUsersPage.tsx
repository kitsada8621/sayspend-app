import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Chip from '@mui/material/Chip';
import LinearProgress from '@mui/material/LinearProgress';
import Stack from '@mui/material/Stack';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableHead from '@mui/material/TableHead';
import TablePagination from '@mui/material/TablePagination';
import TableRow from '@mui/material/TableRow';
import Typography from '@mui/material/Typography';
import { Mail, UserPlus } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { CreateUserDialog } from '../components/CreateUserDialog';
import { DeleteUserDialog } from '../components/DeleteUserDialog';
import { InviteUserDialog } from '../components/InviteUserDialog';
import { PageTitle } from '../components/PageTitle';
import { ResetPasswordDialog } from '../components/ResetPasswordDialog';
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
      <Stack direction="row" sx={{ justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 2 }}>
        <PageTitle title={t('common:users.title')} />
        <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 1 }}>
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
      </Stack>
      {error && <Alert severity="error">{error.message}</Alert>}
      {list.isPending && <LinearProgress aria-label={t('common:loading')} />}
      {list.data && (
        <>
          <TableContainer>
            {/* Narrow cells, so that the actions stay on a phone screen. */}
            <Table sx={{ '& .MuiTableCell-root': { px: { xs: 1, sm: 2 } } }}>
              <TableHead>
                <TableRow>
                  <TableCell>{t('common:users.email')}</TableCell>
                  <TableCell>{t('common:users.status')}</TableCell>
                  <TableCell align="right">{t('common:users.actions')}</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {list.data.users.map((user) => (
                  <TableRow key={user.id}>
                    <TableCell sx={{ wordBreak: 'break-word' }}>
                      {user.email}
                      <Typography variant="body2" color="text.secondary">
                        {t(`common:users.roles.${user.role}`)}
                      </Typography>
                    </TableCell>
                    <TableCell>
                      <Chip size="small" label={t(`common:users.statuses.${user.status}`)} />
                    </TableCell>
                    <TableCell align="right">
                      {/* Nobody can deactivate or delete their own account. */}
                      {user.id !== myId && (
                        <Stack direction={{ xs: 'column', sm: 'row' }} sx={{ justifyContent: 'flex-end', alignItems: 'flex-end' }}>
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
                        </Stack>
                      )}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
          <TablePagination
            component="div"
            count={list.data.totalItems}
            page={page}
            rowsPerPage={PAGE_SIZE}
            rowsPerPageOptions={[]}
            onPageChange={(_, next) => {
              setStatus.reset();
              setPage(next);
            }}
            labelDisplayedRows={({ from, to, count }) => t('common:users.pageRange', { from, to, count })}
            getItemAriaLabel={(type) => t(type === 'next' ? 'common:users.nextPage' : 'common:users.previousPage')}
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
