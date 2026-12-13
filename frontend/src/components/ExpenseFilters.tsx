import Button from '@mui/material/Button';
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

  function choice(name: 'categoryId' | 'paymentMethodId' | 'paid', label: string, options: [string, string][]) {
    return (
      <TextField
        {...field}
        select
        label={label}
        value={filter[name] || ALL}
        onChange={(event) => onChange({ [name]: event.target.value === ALL ? '' : event.target.value })}
        slotProps={{
          input: {
            // Beside the arrow of the select.
            endAdornment: filter[name] ? (
              <InputAdornment position="end" sx={{ mr: 2 }}>
                <IconButton size="small" aria-label={t('common:expense.filter.clearOne', { name: label })} onClick={() => onChange({ [name]: '' })}>
                  <X />
                </IconButton>
              </InputAdornment>
            ) : undefined,
          },
        }}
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

  return (
    <Stack direction="row" useFlexGap spacing={2} sx={{ flexWrap: 'wrap', alignItems: 'flex-start' }}>
      <DateRangeField {...field} from={filter.from} to={filter.to} errors={errors} onChange={onChange} />
      {choice('categoryId', t('common:expense.category'), [
        [NONE, t('common:expense.noCategory')],
        ...categories.map(({ id, name }): [string, string] => [id, name]),
      ])}
      {choice('paymentMethodId', t('common:expense.paymentMethod'), [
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
