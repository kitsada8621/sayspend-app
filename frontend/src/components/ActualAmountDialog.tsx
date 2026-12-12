import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import TextField from '@mui/material/TextField';
import { useId, useState, type SyntheticEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { useSetOccurrence } from '../hooks/useOccurrences';
import type { Occurrence } from '../types/occurrence';
import { formatMoney } from '../utils/format';
import { isMoney } from '../utils/money';

interface Props {
  open: boolean;
  // Kept after closing, for the closing animation.
  occurrence: Occurrence | null;
  onClose: () => void;
}

// The list remounts it for every opening, so what was typed last time needs no reset.
export function ActualAmountDialog({ open, occurrence, onClose }: Props) {
  const { t, i18n } = useTranslation();
  const titleId = useId();
  const set = useSetOccurrence();
  const [amount, setAmount] = useState(occurrence?.actualAmount ?? '');
  const [submitted, setSubmitted] = useState(false);

  if (!occurrence) return null;
  const { fixedCostId, month } = occurrence;

  const text = amount.trim();
  const errorKey = !text ? 'common:occurrence.error.required' : !isMoney(text) ? 'common:occurrence.error.amount' : undefined;
  const message = (submitted && errorKey ? t(errorKey) : undefined) ?? set.fieldErrors.get('actualAmount');

  function send(actualAmount: string | null) {
    set.mutate({ fixedCostId, month, changes: { actualAmount } }, { onSuccess: onClose });
  }

  function submit(event: SyntheticEvent) {
    event.preventDefault();
    setSubmitted(true);
    if (!errorKey) send(text);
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
        </DialogContent>
        <DialogActions sx={{ flexWrap: 'wrap' }}>
          {occurrence.actualAmount !== undefined && (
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
