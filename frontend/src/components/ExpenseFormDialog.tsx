import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Checkbox from '@mui/material/Checkbox';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import Drawer from '@mui/material/Drawer';
import Tab from '@mui/material/Tab';
import Tabs from '@mui/material/Tabs';
import FormControlLabel from '@mui/material/FormControlLabel';
import MenuItem from '@mui/material/MenuItem';
import TextField from '@mui/material/TextField';
import { useId, useState, type SyntheticEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { useIsPhone } from '../hooks/useIsPhone';
import { useSaveExpense } from '../hooks/useExpenses';
import { NEW, NONE, type Expense, type ExpenseInput } from '../types/expense';
import type { Label } from '../types/label';
import { currentMonth } from '../utils/date';
import { expenseErrors, expenseInput, expenseValues, type ExpenseValues } from '../utils/expenseForm';
import { OccurrenceRecorder } from './OccurrenceRecorder';

interface Props {
  open: boolean;
  // The one being edited, or null to add one. Kept after closing, for the closing animation.
  expense: Expense | null;
  categories: Label[];
  paymentMethods: Label[];
  // The Month being viewed, where the Fixed cost tab starts.
  month?: string;
  onClose: () => void;
  // Set to confirm a card with what is typed, in place of saving an Expense.
  draft?: Draft;
}

interface Draft {
  editing: boolean;
  values: ExpenseValues;
  // The Category the card would create.
  newCategory?: string;
  isPending: boolean;
  error: Error | null;
  fieldErrors: Map<string, string>;
  save: (input: ExpenseInput, newCategory: string | undefined, done: () => void) => void;
}

// A dialog on a wide screen, a bottom sheet on a phone. The page remounts it for every
// opening, so what was typed last time needs no reset.
export function ExpenseFormDialog({ open, expense, categories, paymentMethods, month = currentMonth(), onClose, draft }: Props) {
  const { t } = useTranslation();
  const isPhone = useIsPhone();
  const titleId = useId();
  const own = useSaveExpense();
  const save = draft ?? own;
  const [values, setValues] = useState(() => draft?.values ?? expenseValues(expense));
  const [submitted, setSubmitted] = useState(false);
  // Only adding an Expense by hand can record Fixed costs instead.
  const canRecord = !expense && !draft;
  const [tab, setTab] = useState<'new' | 'fixedCost'>('new');
  const errors = expenseErrors(values);

  const set = (changes: Partial<ExpenseValues>) => setValues((current) => ({ ...current, ...changes }));
  const close = () => !save.isPending && onClose();

  function submit(event: SyntheticEvent) {
    event.preventDefault();
    setSubmitted(true);
    if (errors.size > 0) return;
    const input = expenseInput(values);
    if (draft) draft.save(input, values.categoryId === NEW ? draft.newCategory : undefined, onClose);
    else own.mutate({ id: expense?.id, input }, { onSuccess: onClose });
  }

  // An amount is checked while it is typed, the rest once the User asks to save.
  function problem(field: string) {
    const key = submitted || (field === 'amount' && values.amount) ? errors.get(field) : undefined;
    return key ? t(key) : save.fieldErrors.get(field);
  }

  function text(name: 'amount' | 'name' | 'date' | 'note', label: string) {
    const message = problem(name);
    return {
      fullWidth: true,
      margin: 'dense',
      label,
      value: values[name],
      onChange: (event: { target: { value: string } }) => set({ [name]: event.target.value }),
      error: !!message,
      helperText: message,
    } as const;
  }

  function choice(
    name: 'categoryId' | 'paymentMethodId',
    label: string,
    none: string,
    labels: Label[],
    current?: Label,
    proposed?: string,
  ) {
    // The label of the Expense stays a choice while the list is still loading.
    const options = current && !labels.some(({ id }) => id === current.id) ? [current, ...labels] : labels;
    const message = save.fieldErrors.get(name);
    return (
      <TextField
        select
        fullWidth
        margin="dense"
        label={label}
        value={values[name]}
        onChange={(event) => set({ [name]: event.target.value })}
        error={!!message}
        helperText={message}
      >
        <MenuItem value={NONE}>{none}</MenuItem>
        {proposed && <MenuItem value={NEW}>{t('common:proposal.newCategory', { name: proposed })}</MenuItem>}
        {options.map((option) => (
          <MenuItem key={option.id} value={option.id}>
            {option.name}
          </MenuItem>
        ))}
      </TextField>
    );
  }

  const entry = (
    <form noValidate onSubmit={submit}>
      <DialogContent>
        {save.error && save.fieldErrors.size === 0 && (
          <Alert severity="error" sx={{ mb: 2 }}>
            {save.error.message}
          </Alert>
        )}
        <TextField
          {...text('amount', t('common:expense.amount'))}
          autoFocus
          slotProps={{ htmlInput: { inputMode: 'decimal' } }}
        />
        <TextField {...text('name', t('common:expense.name'))} />
        <TextField {...text('date', t('common:expense.date'))} type="date" slotProps={{ inputLabel: { shrink: true } }} />
        {choice(
          'categoryId',
          t('common:expense.category'),
          t('common:expense.noCategory'),
          categories,
          expense?.category,
          draft?.newCategory,
        )}
        {choice(
          'paymentMethodId',
          t('common:expense.paymentMethod'),
          t('common:expense.noPaymentMethod'),
          paymentMethods,
          expense?.paymentMethod,
        )}
        <FormControlLabel
          control={<Checkbox checked={values.paid} onChange={(event) => set({ paid: event.target.checked })} />}
          label={t('common:expense.paid')}
        />
        <TextField {...text('note', t('common:expense.note'))} multiline minRows={2} />
      </DialogContent>
      <DialogActions>
        <Button color="inherit" disabled={save.isPending} onClick={onClose}>
          {t('common:expense.cancel')}
        </Button>
        <Button type="submit" variant="contained" color="accent" loading={save.isPending}>
          {t('common:expense.save')}
        </Button>
      </DialogActions>
    </form>
  );

  const form = (
    <>
      <DialogTitle id={titleId}>{t(expense || draft?.editing ? 'common:expense.editTitle' : 'common:expense.add')}</DialogTitle>
      {canRecord && (
        <Tabs value={tab} onChange={(_, value) => setTab(value)} variant="fullWidth">
          <Tab value="new" label={t('common:occurrence.tabNew')} />
          <Tab value="fixedCost" label={t('common:occurrence.tabFixedCost')} />
        </Tabs>
      )}
      {tab === 'fixedCost' ? <OccurrenceRecorder month={month} onClose={onClose} /> : entry}
    </>
  );

  if (isPhone) {
    return (
      <Drawer
        anchor="bottom"
        open={open}
        onClose={close}
        slotProps={{
          paper: { role: 'dialog', 'aria-modal': true, 'aria-labelledby': titleId, sx: { maxHeight: '90dvh' } },
        }}
      >
        {form}
      </Drawer>
    );
  }
  return (
    <Dialog open={open} onClose={close} aria-labelledby={titleId} fullWidth maxWidth="xs">
      {form}
    </Dialog>
  );
}
