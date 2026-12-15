import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import { useTranslation } from 'react-i18next';
import { useResolveProposal } from '../hooks/useProposals';
import { useRecurring } from '../hooks/useRecurring';
import type { Proposal } from '../types/chat';
import { formatDay, formatMoney, formatMonth } from '../utils/format';
import { DetailList, DetailRow } from './DetailList';
import { ProposalFrame } from './ProposalFrame';

interface Props {
  proposal: Proposal;
  // True while the reply that shows it is still being written.
  waiting?: boolean;
}

// The card that records one Occurrence of a Fixed Cost as an Expense. There is nothing to
// edit on it: the User confirms it or cancels it.
export function OccurrenceProposalCard({ proposal, waiting = false }: Props) {
  const { t, i18n } = useTranslation();
  const resolve = useResolveProposal(proposal.id);
  const fixedCosts = useRecurring('fixedCost', 1, 100);
  const disabled = waiting || resolve.isPending;

  const { month, date, items } = proposal.after ?? {};
  const item = items?.[0];
  const name = fixedCosts.data?.items.find((fixedCost) => fixedCost.id === item?.fixedCostId)?.name;

  return (
    <ProposalFrame
      title={t('common:proposal.title.occurrence.create')}
      status={proposal.status}
      actions={
        <>
          <Button
            variant="contained"
            color="accent"
            disabled={disabled}
            onClick={() => resolve.mutate({ decision: 'confirm' })}
          >
            {t('common:proposal.confirm')}
          </Button>
          <Button color="inherit" disabled={disabled} onClick={() => resolve.mutate({ decision: 'cancel' })}>
            {t('common:proposal.cancel')}
          </Button>
        </>
      }
    >
      <DetailList>
        <DetailRow label={t('common:fixedCost.tab')}>{name ?? '-'}</DetailRow>
        <DetailRow label={t('common:occurrence.month')}>{month && formatMonth(month, i18n.language)}</DetailRow>
        <DetailRow label={t('common:expense.amount')}>{item && formatMoney(item.amount, i18n.language)}</DetailRow>
        <DetailRow label={t('common:expense.date')}>{date && formatDay(date, i18n.language)}</DetailRow>
        <DetailRow label={t('common:expense.status')}>
          {t(item?.paid ? 'common:expense.paid' : 'common:expense.unpaid')}
        </DetailRow>
      </DetailList>
      {resolve.error && (
        <Alert severity="error" sx={{ mt: 1 }}>
          {resolve.error.message}
        </Alert>
      )}
    </ProposalFrame>
  );
}
