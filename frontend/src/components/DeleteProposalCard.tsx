import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardActions from '@mui/material/CardActions';
import CardContent from '@mui/material/CardContent';
import Chip from '@mui/material/Chip';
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

interface Props {
  proposal: Proposal;
  // True while the reply that shows it is still being written.
  waiting?: boolean;
}

// A red card that lists what the agent suggests to delete. Deleting takes a second
// confirmation in a dialog.
export function DeleteProposalCard({ proposal, waiting = false }: Props) {
  const { t, i18n } = useTranslation();
  const titleId = useId();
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
    <Card variant="outlined" role="group" aria-labelledby={titleId} sx={{ my: 1, maxWidth: 'sm', borderColor: 'error.main' }}>
      <CardContent>
        <Typography id={titleId} variant="subtitle1" component="h2" sx={{ color: 'error.main' }}>
          {title}
        </Typography>
        <Box component="ul" sx={{ m: 0, pl: 2.5, overflowWrap: 'anywhere' }}>
          {proposal.targets?.map((target) => (
            <li key={target.id}>
              <Typography variant="body2">{target.before.name}</Typography>
              <Typography variant="body2" sx={{ color: 'text.secondary' }}>
                {details(target)}
              </Typography>
            </li>
          ))}
        </Box>
        {resolve.error && !asking && (
          <Alert severity="error" sx={{ mt: 1 }}>
            {resolve.error.message}
          </Alert>
        )}
      </CardContent>
      <CardActions sx={{ px: 2, pb: 2, flexWrap: 'wrap' }}>
        {pending ? (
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
        ) : (
          <Chip
            color={proposal.status === 'confirmed' ? 'success' : 'default'}
            label={t(`common:proposal.status.${proposal.status === 'confirmed' ? 'deleted' : proposal.status}`)}
          />
        )}
      </CardActions>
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
    </Card>
  );
}
