import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import Typography from '@mui/material/Typography';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useResolveProposal } from '../hooks/useProposals';
import type { Proposal } from '../types/chat';
import { formatDay, formatMoney, formatMonth } from '../utils/format';
import { ProposalFrame } from './ProposalFrame';

interface Props {
  proposal: Proposal;
  // True while the reply that shows it is still being written.
  waiting?: boolean;
}

// A red card that lists what the agent suggests to delete. Deleting takes a second
// confirmation in a dialog.
export function DeleteProposalCard({ proposal, waiting = false }: Props) {
  const { t, i18n } = useTranslation();
  const dialogTitleId = useId();
  const resolve = useResolveProposal(proposal.id);
  const [asking, setAsking] = useState(false);
  const pending = proposal.status === 'pending';
  const disabled = waiting || resolve.isPending;
  const title = t(`common:proposal.title.${proposal.entity}.delete`);

  const money = (amount: string) => formatMoney(amount, i18n.language);

  // What tells one record from another, after its name.
  function details({ before }: NonNullable<Proposal['targets']>[number]) {
    const parts: string[] = [];
    if (before.month) {
      parts.push(formatMonth(before.month, i18n.language));
      parts.push(
        before.actualAmount
          ? money(before.actualAmount)
          : t('common:proposal.estimate', { amount: money(before.estimatedAmount ?? '0') }),
      );
      parts.push(t(before.paid ? 'common:expense.paid' : 'common:expense.unpaid'));
    }
    if (before.amount) parts.push(money(before.amount));
    if (before.date) parts.push(formatDay(before.date, i18n.language));
    if (before.category) parts.push(before.category.name);
    return parts.join(' · ');
  }

  return (
    <ProposalFrame
      danger
      title={title}
      status={proposal.status}
      actions={
        <>
          <Button
            variant="contained"
            color="error"
            disabled={disabled}
            onClick={() => {
              resolve.reset();
              setAsking(true);
            }}
          >
            {t('common:proposal.delete')}
          </Button>
          <Button color="inherit" disabled={disabled} onClick={() => resolve.mutate({ decision: 'cancel' })}>
            {t('common:proposal.cancel')}
          </Button>
        </>
      }
      dialogs={
          <Dialog
            open={asking && pending}
            onClose={() => !resolve.isPending && setAsking(false)}
            aria-labelledby={dialogTitleId}
            fullWidth
            maxWidth="xs"
          >
            <DialogTitle id={dialogTitleId}>{title}</DialogTitle>
            <DialogContent>
              {resolve.error && (
                <Alert severity="error" sx={{ mb: 2 }}>
                  {resolve.error.message}
                </Alert>
              )}
              <DialogContentText>{t('common:proposal.deleteWarning')}</DialogContentText>
            </DialogContent>
            <DialogActions>
              <Button color="inherit" disabled={resolve.isPending} onClick={() => setAsking(false)}>
                {t('common:proposal.cancel')}
              </Button>
              <Button
                variant="contained"
                color="error"
                loading={resolve.isPending}
                onClick={() => resolve.mutate({ decision: 'confirm', body: { secondConfirmation: true } })}
              >
                {t('common:proposal.confirmDelete')}
              </Button>
            </DialogActions>
          </Dialog>
      }
    >
      <Box component="ul" sx={{ m: 0, p: 0, listStyle: 'none', '& > li + li': { borderTop: 1, borderColor: 'divider' } }}>
        {proposal.targets?.map((target) => (
          <Box component="li" key={target.id} sx={{ py: 1 }}>
            <Typography sx={{ fontSize: 11, fontWeight: 600 }}>{target.before.name}</Typography>
            <Typography sx={{ fontSize: 11, color: 'text.secondary' }}>{details(target)}</Typography>
          </Box>
        ))}
      </Box>
      {resolve.error && !asking && (
        <Alert severity="error" sx={{ mt: 1 }}>
          {resolve.error.message}
        </Alert>
      )}
    </ProposalFrame>
  );
}
