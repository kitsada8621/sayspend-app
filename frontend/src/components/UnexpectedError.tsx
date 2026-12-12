import Alert from '@mui/material/Alert';
import { useTranslation } from 'react-i18next';

export function UnexpectedError() {
  const { t } = useTranslation();
  return <Alert severity="error">{t('common:error.unexpected')}</Alert>;
}
