import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Checkbox from '@mui/material/Checkbox';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import FormControlLabel from '@mui/material/FormControlLabel';
import LinearProgress from '@mui/material/LinearProgress';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import { useState, type SyntheticEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { useRecordOccurrences } from '../hooks/useExpenses';
import { useOccurrences } from '../hooks/useOccurrences';
import { today } from '../utils/date';
import { formatMoney } from '../utils/format';
import { isMoney } from '../utils/money';

// The most the API lists at once. A User with more Fixed Costs than this in one Month is not expected.
const PAGE_SIZE = 100;

// What the User changed in one row. A row that was not touched holds the defaults.
interface Row {
  selected?: boolean;
  amount?: string;
  paid?: boolean;
}

interface Props {
  // The Month being viewed, which the picker starts at.
  month: string;
  onClose: () => void;
}

/** The "from Fixed cost" tab of the form: records the Occurrences of a Month as Expenses. */
export function OccurrenceRecorder({ month: viewed, onClose }: Props) {
  const { t, i18n } = useTranslation();
  const [month, setMonth] = useState(viewed);
  const [date, setDate] = useState(today);
  const [rows, setRows] = useState<Record<string, Row>>({});
  const [submitted, setSubmitted] = useState(false);
  const list = useOccurrences(month, 1, PAGE_SIZE);
  const record = useRecordOccurrences();

  // The list of another Month stays on screen while this one loads, and is not offered.
  const open = (list.isPlaceholderData ? [] : (list.data?.items ?? [])).filter((occurrence) => !occurrence.recorded);
  const chosen = open.filter((occurrence) => rows[occurrence.fixedCostId]?.selected);
  const amountOf = (id: string, fallback: string) => rows[id]?.amount ?? fallback;
  const set = (id: string, changes: Row) => setRows((current) => ({ ...current, [id]: { ...current[id], ...changes } }));

  const badAmount = (id: string, fallback: string) => !isMoney(amountOf(id, fallback).trim());
  const invalid = !month || !date || chosen.some((occurrence) => badAmount(occurrence.fixedCostId, occurrence.amount));

  function submit(event: SyntheticEvent) {
    event.preventDefault();
    setSubmitted(true);
    if (invalid || chosen.length === 0) return;
    record.mutate(
      {
        month,
        date,
        items: chosen.map((occurrence) => ({
          fixedCostId: occurrence.fixedCostId,
          amount: amountOf(occurrence.fixedCostId, occurrence.amount).trim(),
          paid: rows[occurrence.fixedCostId]?.paid ?? true,
        })),
      },
      { onSuccess: onClose },
    );
  }

  const failure = record.error && record.fieldErrors.size === 0 ? record.error : null;

  return (
    <form noValidate onSubmit={submit}>
      <DialogContent>
        {failure && (
          <Alert severity="error" sx={{ mb: 2 }}>
            {failure.message}
          </Alert>
        )}
        <TextField
          fullWidth
          margin="dense"
          type="month"
          label={t('common:occurrence.month')}
          value={month}
          onChange={(event) => {
            setMonth(event.target.value);
            setRows({});
          }}
          error={record.fieldErrors.has('month')}
          helperText={record.fieldErrors.get('month')}
          slotProps={{ inputLabel: { shrink: true } }}
        />
        <TextField
          fullWidth
          margin="dense"
          type="date"
          label={t('common:occurrence.date')}
          value={date}
          onChange={(event) => setDate(event.target.value)}
          error={(submitted && !date) || record.fieldErrors.has('date')}
          helperText={record.fieldErrors.get('date') ?? (submitted && !date ? t('common:expense.error.required') : undefined)}
          slotProps={{ inputLabel: { shrink: true } }}
        />
        {list.isPending && !!month && <LinearProgress aria-label={t('common:loading')} sx={{ mt: 2 }} />}
        {list.error && (
          <Alert severity="error" sx={{ mt: 2 }}>
            {list.error.message}
          </Alert>
        )}
        {list.data && open.length === 0 && (
          <Typography color="text.secondary" sx={{ mt: 2 }}>
            {t('common:occurrence.empty')}
          </Typography>
        )}
        {open.map((occurrence) => {
          const id = occurrence.fixedCostId;
          const selected = !!rows[id]?.selected;
          // The server counts the items in the order they were sent.
          const index = chosen.indexOf(occurrence);
          const message =
            record.fieldErrors.get(`items[${index}].amount`) ??
            (submitted && selected && badAmount(id, occurrence.amount) ? t('common:expense.error.amount') : undefined);
          return (
            <Box key={id} sx={{ display: 'flex', alignItems: 'flex-start', gap: 1, mt: 1.5, flexWrap: 'wrap' }}>
              <Checkbox
                checked={selected}
                onChange={(_, checked) => set(id, { selected: checked })}
                slotProps={{ input: { 'aria-label': t('common:occurrence.select', { name: occurrence.name }) } }}
              />
              <Box sx={{ flex: '1 1 8rem', minWidth: 0, pt: 1, overflowWrap: 'anywhere' }}>
                <Typography>{occurrence.name}</Typography>
                {occurrence.installmentCount !== undefined && (
                  <Typography variant="body2" color="text.secondary">
                    {t('common:occurrence.installment', { number: occurrence.installmentNumber, count: occurrence.installmentCount })}
                  </Typography>
                )}
              </Box>
              <TextField
                size="small"
                label={t('common:occurrence.amount', { name: occurrence.name })}
                value={amountOf(id, occurrence.amount)}
                onChange={(event) => set(id, { amount: event.target.value })}
                error={!!message}
                helperText={message ?? formatMoney(occurrence.amount, i18n.language)}
                slotProps={{ htmlInput: { inputMode: 'decimal' } }}
                sx={{ flex: '0 1 9rem' }}
              />
              <FormControlLabel
                control={
                  <Checkbox
                    checked={rows[id]?.paid ?? true}
                    onChange={(_, checked) => set(id, { paid: checked })}
                    slotProps={{ input: { 'aria-label': t('common:occurrence.paidOf', { name: occurrence.name }) } }}
                  />
                }
                label={t('common:expense.paid')}
              />
            </Box>
          );
        })}
      </DialogContent>
      <DialogActions>
        <Button color="inherit" disabled={record.isPending} onClick={onClose}>
          {t('common:expense.cancel')}
        </Button>
        <Button type="submit" variant="contained" color="accent" loading={record.isPending} disabled={chosen.length === 0}>
          {t('common:expense.save')}
        </Button>
      </DialogActions>
    </form>
  );
}
