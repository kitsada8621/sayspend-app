import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Chip from '@mui/material/Chip';
import IconButton from '@mui/material/IconButton';
import InputAdornment from '@mui/material/InputAdornment';
import MenuItem from '@mui/material/MenuItem';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import { X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { NONE, type ExpenseFilter } from '../types/expense';
import type { Label } from '../types/label';
import { DateRangeField } from './DateRangeField';

interface Props {
  filter: ExpenseFilter;
  categories: Label[];
  paymentMethods: Label[];
  // What the server refused, by query parameter.
  errors: Map<string, string>;
  // Whether anything narrows the Month.
  filtered: boolean;
  onChange: (changes: Partial<ExpenseFilter>) => void;
  onClear: () => void;
}

const ALL = 'all';

export function ExpenseFilters({ filter, categories, paymentMethods, errors, filtered, onChange, onClear }: Props) {
  const { t } = useTranslation();
  const field = { sx: { minWidth: 200, flex: '1 1 200px' } } as const;

  // Clears from beside the arrow of the select.
  function clearButton(label: string, onClear: () => void) {
    return (
      <InputAdornment position="end" sx={{ mr: 2 }}>
        <IconButton size="small" aria-label={t('common:expense.filter.clearOne', { name: label })} onClick={onClear}>
          <X />
        </IconButton>
      </InputAdornment>
    );
  }

  function choice(name: 'paid', label: string, options: [string, string][]) {
    return (
      <TextField
        {...field}
        select
        label={label}
        value={filter[name] || ALL}
        onChange={(event) => onChange({ [name]: event.target.value === ALL ? '' : (event.target.value as ExpenseFilter['paid']) })}
        slotProps={{ input: { endAdornment: filter[name] ? clearButton(label, () => onChange({ [name]: '' })) : undefined } }}
      >
        <MenuItem value={ALL}>{t('common:expense.all')}</MenuItem>
        {options.map(([value, text]) => (
          <MenuItem key={value} value={value}>
            {text}
          </MenuItem>
        ))}
      </TextField>
    );
  }

  // Any of several values, shown as chips.
  function multiChoice(name: 'categoryIds' | 'paymentMethodIds', label: string, options: [string, string][]) {
    const names = new Map(options);
    const chosen = filter[name];
    return (
      <TextField
        {...field}
        select
        label={label}
        value={chosen}
        onChange={(event) => {
          const value = event.target.value as unknown;
          onChange({ [name]: typeof value === 'string' ? value.split(',') : value });
        }}
        slotProps={{
          // The text "All" stands in for the empty value.
          inputLabel: { shrink: true },
          select: {
            multiple: true,
            displayEmpty: true,
            renderValue: (selected) =>
              (selected as string[]).length === 0 ? (
                t('common:expense.all')
              ) : (
                <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 0.5 }}>
                  {(selected as string[]).map((id) => (
                    <Chip key={id} size="small" label={names.get(id) ?? id} />
                  ))}
                </Box>
              ),
          },
          input: { endAdornment: chosen.length ? clearButton(label, () => onChange({ [name]: [] })) : undefined },
        }}
      >
        {options.map(([value, text]) => (
          <MenuItem key={value} value={value}>
            {text}
          </MenuItem>
        ))}
      </TextField>
    );
  }

  return (
    <Stack direction="row" useFlexGap spacing={2} sx={{ flexWrap: 'wrap', alignItems: 'flex-start' }}>
      <DateRangeField {...field} from={filter.from} to={filter.to} errors={errors} onChange={onChange} />
      {multiChoice('categoryIds', t('common:expense.category'), [
        [NONE, t('common:expense.noCategory')],
        ...categories.map(({ id, name }): [string, string] => [id, name]),
      ])}
      {multiChoice('paymentMethodIds', t('common:expense.paymentMethod'), [
        [NONE, t('common:expense.noPaymentMethod')],
        ...paymentMethods.map(({ id, name }): [string, string] => [id, name]),
      ])}
      {choice('paid', t('common:expense.filter.status'), [
        ['true', t('common:expense.paid')],
        ['false', t('common:expense.unpaid')],
      ])}
      {filtered && (
        <Button color="inherit" onClick={onClear}>
          {t('common:expense.filter.clear')}
        </Button>
      )}
    </Stack>
  );
}
