import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardActions from '@mui/material/CardActions';
import CardContent from '@mui/material/CardContent';
import Chip from '@mui/material/Chip';
import Typography from '@mui/material/Typography';
import { useId, useState, type ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { useAllLabels } from '../hooks/useLabels';
import { useResolveProposal } from '../hooks/useProposals';
import type { Proposal, ProposalEdit } from '../types/chat';
import type { Label } from '../types/label';
import { formatDay, formatMoney, formatMonth } from '../utils/format';
import { proposalValues } from '../utils/expenseForm';
import { ActualAmountDialog } from './ActualAmountDialog';
import { DeleteProposalCard } from './DeleteProposalCard';
import { ExpenseFormDialog } from './ExpenseFormDialog';
import { LabelFormDialog } from './LabelFormDialog';
import { RecurringFormDialog } from './RecurringFormDialog';

interface Props {
  proposal: Proposal;
  // True while the reply that shows it is still being written.
  waiting?: boolean;
}

// A confirmation card: what the agent suggests, and the User's decision on it.
export function ProposalCard(props: Props) {
  return props.proposal.action === 'delete' ? <DeleteProposalCard {...props} /> : <ChangeProposalCard {...props} />;
}

function ChangeProposalCard({ proposal, waiting = false }: Props) {
  const { t, i18n } = useTranslation();
  const titleId = useId();
  const resolve = useResolveProposal(proposal.id);
  const categories = useAllLabels('category');
  const paymentMethods = useAllLabels('paymentMethod');
  const [editing, setEditing] = useState(false);
  // Every opening of the form gets a new number, which is its key.
  const [opening, setOpening] = useState(0);

  const { newCategory } = proposal;
  const after: NonNullable<Proposal['after']> = proposal.after ?? {};
  const before = proposal.targets?.[0]?.before;
  const { entity } = proposal;
  const isExpense = entity === 'expense';
  const isRecurring = entity === 'fixedCost' || entity === 'income';
  const pending = proposal.status === 'pending';
  const disabled = waiting || resolve.isPending;

  const named = (labels: Label[] | undefined, id: string | undefined, known: Label | undefined) =>
    labels?.find((label) => label.id === id)?.name ?? (known?.id === id ? known?.name : undefined);
  const money = (amount?: string) => (amount ? formatMoney(amount, i18n.language) : undefined);
  const day = (date?: string) => (date ? formatDay(date, i18n.language) : undefined);
  const paid = (value?: boolean) => t(value ? 'common:expense.paid' : 'common:expense.unpaid');
  const category = newCategory ? (
    <Chip size="small" color="info" label={t('common:proposal.newCategory', { name: newCategory.name })} />
  ) : (
    (named(categories.data, after.categoryId, before?.category) ?? t('common:expense.noCategory'))
  );

  // An Occurrence is named, with its Month and estimate, in what it holds now only.
  const occurrence = entity === 'occurrence' && before ? before : undefined;
  const actual = (amount: string | undefined) =>
    money(amount) ?? t('common:proposal.estimate', { amount: money(occurrence?.estimatedAmount) });
  const count = (value: number | undefined) => value?.toString() ?? t('common:proposal.noEnd');
  // The Fixed Cost and Month of an Occurrence are its id.
  const fixedCostId = proposal.targets?.[0]?.id.split(':')[0] ?? '';
  const draft = {
    isPending: resolve.isPending,
    error: resolve.error,
    fieldErrors: resolve.fieldErrors,
  };
  const confirm = (edit: ProposalEdit, done: () => void) =>
    resolve.mutate({ decision: 'confirm', body: edit }, { onSuccess: done });

  // One field: what it will hold and, for a change, what it holds now.
  function row(label: string, value: ReactNode, old?: string) {
    return (
      <Box sx={{ display: 'flex', flexWrap: 'wrap', columnGap: 1, alignItems: 'baseline' }}>
        <Typography component="dt" variant="body2" sx={{ color: 'text.secondary', minWidth: (theme) => theme.spacing(14) }}>
          {label}
        </Typography>
        <Box component="dd" sx={{ m: 0, display: 'flex', flexWrap: 'wrap', columnGap: 1, overflowWrap: 'anywhere' }}>
          {old !== undefined && old !== value && (
            <Typography component="del" variant="body2" sx={{ color: 'text.secondary' }}>
              {old}
            </Typography>
          )}
          <Typography component="span" variant="body2">
            {value}
          </Typography>
        </Box>
      </Box>
    );
  }

  return (
    <Card variant="outlined" role="group" aria-labelledby={titleId} sx={{ my: 1, maxWidth: 'sm' }}>
      <CardContent>
        <Typography id={titleId} variant="subtitle1" component="h2">
          {t(`common:proposal.title.${proposal.entity}.${proposal.action}`)}
        </Typography>
        <Box component="dl" sx={{ m: 0 }}>
          {row(t('common:expense.name'), after.name ?? before?.name, before?.name)}
          {isExpense && (
            <>
              {row(t('common:expense.amount'), money(after.amount), money(before?.amount))}
              {row(t('common:expense.date'), day(after.date), day(before?.date))}
              {row(
                t('common:expense.category'),
                category,
                before && (before.category?.name ?? t('common:expense.noCategory')),
              )}
              {row(
                t('common:expense.paymentMethod'),
                named(paymentMethods.data, after.paymentMethodId, before?.paymentMethod) ??
                  t('common:expense.noPaymentMethod'),
                before && (before.paymentMethod?.name ?? t('common:expense.noPaymentMethod')),
              )}
              {(after.paid || before?.paid) && row(t('common:expense.status'), paid(after.paid), before && paid(before.paid))}
              {(after.note || before?.note) && row(t('common:expense.note'), after.note ?? '', before?.note)}
            </>
          )}
          {isRecurring && row(t('common:recurring.amount'), money(after.amount), money(before?.amount))}
          {entity === 'fixedCost' &&
            row(
              t('common:proposal.installments'),
              count(after.installmentCount),
              before && count(before.installmentCount),
            )}
          {occurrence?.month && (
            <>
              {row(t('common:proposal.month'), formatMonth(occurrence.month, i18n.language))}
              {row(t('common:proposal.estimatedAmount'), money(occurrence.estimatedAmount))}
              {row(t('common:occurrence.actualAmount'), actual(after.actualAmount), actual(occurrence.actualAmount))}
              {row(t('common:expense.status'), paid(after.paid), paid(occurrence.paid))}
            </>
          )}
        </Box>
        {resolve.error && !editing && (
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
              color="accent"
              disabled={disabled}
              onClick={() => resolve.mutate({ decision: 'confirm' })}
            >
              {t('common:proposal.confirm')}
            </Button>
            <Button
              variant="outlined"
              disabled={disabled}
              onClick={() => {
                resolve.reset();
                setOpening((current) => current + 1);
                setEditing(true);
              }}
            >
              {t('common:proposal.edit')}
            </Button>
            <Button color="inherit" disabled={disabled} onClick={() => resolve.mutate({ decision: 'cancel' })}>
              {t('common:proposal.cancel')}
            </Button>
          </>
        ) : (
          <Chip
            color={proposal.status === 'confirmed' ? 'success' : 'default'}
            label={t(`common:proposal.status.${proposal.status}`)}
          />
        )}
      </CardActions>
      {opening > 0 && isExpense && (
        <ExpenseFormDialog
          key={opening}
          open={editing && pending}
          expense={null}
          categories={categories.data ?? []}
          paymentMethods={paymentMethods.data ?? []}
          draft={{
            ...draft,
            editing: proposal.action === 'update',
            values: proposalValues(proposal),
            newCategory: newCategory?.name,
            save: (input, name, done) => confirm({ after: input, newCategory: name ? { name } : undefined }, done),
          }}
          onClose={() => setEditing(false)}
        />
      )}
      {opening > 0 && isRecurring && (
        <RecurringFormDialog
          key={opening}
          kind={entity}
          open={editing && pending}
          item={null}
          draft={{
            ...draft,
            editing: proposal.action === 'update',
            values: {
              name: after.name ?? '',
              amount: after.amount ?? '',
              installmentCount: after.installmentCount?.toString() ?? '',
            },
            save: (input, done) => confirm({ after: input }, done),
          }}
          onClose={() => setEditing(false)}
        />
      )}
      {opening > 0 && occurrence && (
        <ActualAmountDialog
          key={opening}
          open={editing && pending}
          occurrence={{
            fixedCostId,
            name: occurrence.name ?? '',
            month: occurrence.month ?? '',
            estimatedAmount: occurrence.estimatedAmount ?? '0',
            actualAmount: after.actualAmount,
            paid: after.paid ?? false,
          }}
          draft={{ ...draft, save: (changes, done) => confirm({ after: changes }, done) }}
          onClose={() => setEditing(false)}
        />
      )}
      {opening > 0 && (entity === 'category' || entity === 'paymentMethod') && (
        <LabelFormDialog
          key={opening}
          open={editing && pending}
          kind={entity}
          label={proposal.action === 'update' ? { id: proposal.targets?.[0]?.id ?? '', name: after.name ?? '' } : null}
          draft={{
            ...draft,
            name: after.name ?? '',
            save: (name, done) => confirm({ after: { name: name.trim() } }, done),
          }}
          onClose={() => setEditing(false)}
        />
      )}
    </Card>
  );
}
