import TablePagination from '@mui/material/TablePagination';
import type { SxProps, Theme } from '@mui/material/styles';
import { useTranslation } from 'react-i18next';

interface Props {
  // Counted from 0, as MUI does.
  page: number;
  pageSize: number;
  totalItems: number;
  onChange: (page: number) => void;
  sx?: SxProps<Theme>;
}

/** The previous and next buttons under a paged list. */
export function Pager({ page, pageSize, totalItems, onChange, sx }: Props) {
  const { t } = useTranslation();

  return (
    <TablePagination
      component="div"
      count={totalItems}
      page={page}
      rowsPerPage={pageSize}
      rowsPerPageOptions={[]}
      onPageChange={(_, next) => onChange(next)}
      labelDisplayedRows={({ from, to, count }) => t('common:pagination.range', { from, to, count })}
      getItemAriaLabel={(type) => t(type === 'next' ? 'common:pagination.nextPage' : 'common:pagination.previousPage')}
      sx={sx}
    />
  );
}
