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
import type { Proposal } from '../types/chat';
import type { Label } from '../types/label';
import { formatDay, formatMoney } from '../utils/format';
import { proposalValues } from '../utils/expenseForm';
import { ExpenseFormDialog } from './ExpenseFormDialog';
import { LabelFormDialog } from './LabelFormDialog';

interface Props {
  proposal: Proposal;
  // True while the reply that shows it is still being written.
  waiting?: boolean;
}

// A confirmation card: what the agent suggests, and the User's decision on it.
export function ProposalCard({ proposal, waiting = false }: Props) {
  const { t, i18n } = useTranslation();
  const titleId = useId();
  const resolve = useResolveProposal(proposal.id);
  const categories = useAllLabels('category');
  const paymentMethods = useAllLabels('paymentMethod');
  const [editing, setEditing] = useState(false);
  // Every opening of the form gets a new number, which is its key.
  const [opening, setOpening] = useState(0);

  const { after, newCategory } = proposal;
  const before = proposal.targets?.[0]?.before;
  const isExpense = proposal.entity === 'expense';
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
          {row(t('common:expense.name'), after.name, before?.name)}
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
            editing: proposal.action === 'update',
            values: proposalValues(proposal),
            newCategory: newCategory?.name,
            isPending: resolve.isPending,
            error: resolve.error,
            fieldErrors: resolve.fieldErrors,
            save: (input, name, done) =>
              resolve.mutate(
                { decision: 'confirm', edit: { after: input, newCategory: name ? { name } : undefined } },
                { onSuccess: done },
              ),
          }}
          onClose={() => setEditing(false)}
        />
      )}
      {opening > 0 && !isExpense && (
        <LabelFormDialog
          key={opening}
          open={editing && pending}
          kind="category"
          label={proposal.action === 'update' ? { id: proposal.targets?.[0]?.id ?? '', name: after.name } : null}
          draft={{
            name: after.name,
            isPending: resolve.isPending,
            error: resolve.error,
            fieldErrors: resolve.fieldErrors,
            save: (name, done) =>
              resolve.mutate({ decision: 'confirm', edit: { after: { name: name.trim() } } }, { onSuccess: done }),
          }}
          onClose={() => setEditing(false)}
        />
      )}
    </Card>
  );
}
