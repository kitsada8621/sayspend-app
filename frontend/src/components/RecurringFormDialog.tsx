import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import TextField from '@mui/material/TextField';
import { useId, useState, type SyntheticEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { useSaveRecurring } from '../hooks/useRecurring';
import type { Recurring, RecurringInput, RecurringKind, RecurringValues } from '../types/recurring';
import { recurringErrors, recurringInput } from '../utils/recurringForm';

interface Props {
  kind: RecurringKind;
  open: boolean;
  // The one being edited, or null to add one. Kept after closing, for the closing animation.
  item: Recurring | null;
  onClose: () => void;
  // Set to confirm a card with what is typed, in place of saving a record.
  draft?: {
    editing: boolean;
    values: RecurringValues;
    isPending: boolean;
    error: Error | null;
    fieldErrors: Map<string, string>;
    save: (input: RecurringInput, done: () => void) => void;
  };
}

// The list remounts it for every opening, so what was typed last time needs no reset.
export function RecurringFormDialog({ kind, open, item, onClose, draft }: Props) {
  const { t } = useTranslation();
  const titleId = useId();
  const own = useSaveRecurring(kind);
  const save = draft ?? own;
  const [values, setValues] = useState<RecurringValues>(() => draft?.values ?? {
    name: item?.name ?? '',
    amount: item?.amount ?? '',
    installmentCount: item?.installmentCount?.toString() ?? '',
  });
  const [submitted, setSubmitted] = useState(false);
  const errors = recurringErrors(values);

  function submit(event: SyntheticEvent) {
    event.preventDefault();
    setSubmitted(true);
    if (errors.size > 0) return;
    if (draft) draft.save(recurringInput(kind, values), onClose);
    else own.mutate({ id: item?.id, values }, { onSuccess: onClose });
  }

  function field(name: keyof RecurringValues, label: string) {
    const key = submitted ? errors.get(name) : undefined;
    const message = key ? t(key) : save.fieldErrors.get(name);
    return {
      fullWidth: true,
      margin: 'dense',
      label,
      value: values[name],
      onChange: (event: { target: { value: string } }) => setValues((current) => ({ ...current, [name]: event.target.value })),
      error: !!message,
      helperText: message,
    } as const;
  }

  return (
    <Dialog open={open} onClose={() => !save.isPending && onClose()} aria-labelledby={titleId} fullWidth maxWidth="xs">
      <form noValidate onSubmit={submit}>
        <DialogTitle id={titleId}>{t(item || draft?.editing ? `common:${kind}.editTitle` : `common:${kind}.add`)}</DialogTitle>
        <DialogContent>
          {save.error && save.fieldErrors.size === 0 && (
            <Alert severity="error" sx={{ mb: 2 }}>
              {save.error.message}
            </Alert>
          )}
          <TextField {...field('name', t('common:recurring.name'))} autoFocus />
          <TextField {...field('amount', t('common:recurring.amount'))} slotProps={{ htmlInput: { inputMode: 'decimal' } }} />
          {kind === 'fixedCost' && (
            <TextField
              {...field('installmentCount', t('common:recurring.installmentCount'))}
              slotProps={{ htmlInput: { inputMode: 'numeric' } }}
            />
          )}
        </DialogContent>
        <DialogActions>
          <Button color="inherit" disabled={save.isPending} onClick={onClose}>
            {t('common:recurring.cancel')}
          </Button>
          <Button type="submit" variant="contained" color="accent" loading={save.isPending}>
            {t('common:recurring.save')}
          </Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}
