import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import TextField from '@mui/material/TextField';
import { useId, useState, type SyntheticEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { useSaveIncome } from '../hooks/useIncomes';
import type { Income } from '../types/income';
import { incomeErrors } from '../utils/incomeForm';

interface Props {
  open: boolean;
  // The one being edited, or null to add one. Kept after closing, for the closing animation.
  income: Income | null;
  onClose: () => void;
}

// The list remounts it for every opening, so what was typed last time needs no reset.
export function IncomeFormDialog({ open, income, onClose }: Props) {
  const { t } = useTranslation();
  const titleId = useId();
  const save = useSaveIncome();
  const [values, setValues] = useState(() => ({ name: income?.name ?? '', amount: income?.amount ?? '' }));
  const [submitted, setSubmitted] = useState(false);
  const errors = incomeErrors(values);

  function submit(event: SyntheticEvent) {
    event.preventDefault();
    setSubmitted(true);
    if (errors.size === 0) save.mutate({ id: income?.id, input: values }, { onSuccess: onClose });
  }

  function field(name: 'name' | 'amount', label: string) {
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
        <DialogTitle id={titleId}>{t(income ? 'common:income.editTitle' : 'common:income.add')}</DialogTitle>
        <DialogContent>
          {save.error && save.fieldErrors.size === 0 && (
            <Alert severity="error" sx={{ mb: 2 }}>
              {save.error.message}
            </Alert>
          )}
          <TextField {...field('name', t('common:income.name'))} autoFocus />
          <TextField {...field('amount', t('common:income.amount'))} slotProps={{ htmlInput: { inputMode: 'decimal' } }} />
        </DialogContent>
        <DialogActions>
          <Button color="inherit" disabled={save.isPending} onClick={onClose}>
            {t('common:income.cancel')}
          </Button>
          <Button type="submit" variant="contained" color="accent" loading={save.isPending}>
            {t('common:income.save')}
          </Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}
