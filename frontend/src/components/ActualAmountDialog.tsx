import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Checkbox from '@mui/material/Checkbox';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import FormControlLabel from '@mui/material/FormControlLabel';
import TextField from '@mui/material/TextField';
import { useId, useState, type SyntheticEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { useSetOccurrence } from '../hooks/useOccurrences';
import type { Occurrence, OccurrenceChanges } from '../types/occurrence';
import { formatMoney } from '../utils/format';
import { isMoney } from '../utils/money';

interface Props {
  open: boolean;
  // Kept after closing, for the closing animation.
  occurrence: Pick<Occurrence, 'fixedCostId' | 'name' | 'month' | 'estimatedAmount' | 'actualAmount' | 'paid'> | null;
  onClose: () => void;
  // Set to confirm a card with what the form holds, in place of recording it. The card may
  // also change the Paid Status, so the form has it too.
  draft?: {
    isPending: boolean;
    error: Error | null;
    fieldErrors: Map<string, string>;
    save: (changes: OccurrenceChanges, done: () => void) => void;
  };
}

// The list remounts it for every opening, so what was typed last time needs no reset.
export function ActualAmountDialog({ open, occurrence, onClose, draft }: Props) {
  const { t, i18n } = useTranslation();
  const titleId = useId();
  const own = useSetOccurrence();
  const set = draft ?? own;
  const [paid, setPaid] = useState(occurrence?.paid ?? false);
  const [amount, setAmount] = useState(occurrence?.actualAmount ?? '');
  const [submitted, setSubmitted] = useState(false);

  if (!occurrence) return null;
  const { fixedCostId, month } = occurrence;

  const text = amount.trim();
  // A card may leave the amount at the estimate, which an empty field says.
  const errorKey = !text
    ? draft
      ? undefined
      : 'common:occurrence.error.required'
    : !isMoney(text)
      ? 'common:occurrence.error.amount'
      : undefined;
  const message = (submitted && errorKey ? t(errorKey) : undefined) ?? set.fieldErrors.get('actualAmount');

  function send(actualAmount: string | null) {
    own.mutate({ fixedCostId, month, changes: { actualAmount } }, { onSuccess: onClose });
  }

  function submit(event: SyntheticEvent) {
    event.preventDefault();
    setSubmitted(true);
    if (errorKey) return;
    if (draft) draft.save({ actualAmount: text || null, paid }, onClose);
    else send(text);
  }

  return (
    <Dialog open={open} onClose={() => !set.isPending && onClose()} aria-labelledby={titleId} fullWidth maxWidth="xs">
      <form noValidate onSubmit={submit}>
        <DialogTitle id={titleId} sx={{ overflowWrap: 'anywhere' }}>
          {t('common:occurrence.edit', { name: occurrence.name })}
        </DialogTitle>
        <DialogContent>
          {set.error && set.fieldErrors.size === 0 && (
            <Alert severity="error" sx={{ mb: 2 }}>
              {set.error.message}
            </Alert>
          )}
          <TextField
            fullWidth
            autoFocus
            margin="dense"
            label={t('common:occurrence.actualAmount')}
            value={amount}
            onChange={(event) => setAmount(event.target.value)}
            error={!!message}
            helperText={
              message ?? t('common:occurrence.estimated', { amount: formatMoney(occurrence.estimatedAmount, i18n.language) })
            }
            slotProps={{ htmlInput: { inputMode: 'decimal' } }}
          />
          {draft && (
            <FormControlLabel
              control={<Checkbox checked={paid} onChange={(_, checked) => setPaid(checked)} />}
              label={t('common:occurrence.paid', { name: occurrence.name })}
            />
          )}
        </DialogContent>
        <DialogActions sx={{ flexWrap: 'wrap' }}>
          {!draft && occurrence.actualAmount !== undefined && (
            <Button color="inherit" disabled={set.isPending} onClick={() => send(null)}>
              {t('common:occurrence.useEstimate')}
            </Button>
          )}
          <Button color="inherit" disabled={set.isPending} onClick={onClose}>
            {t('common:occurrence.cancel')}
          </Button>
          <Button type="submit" variant="contained" color="accent" loading={set.isPending}>
            {t('common:occurrence.save')}
          </Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}
