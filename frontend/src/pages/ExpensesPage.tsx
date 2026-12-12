import { useTranslation } from 'react-i18next';
import { PageTitle } from '../components/PageTitle';

export function ExpensesPage() {
  const { t } = useTranslation();
  return <PageTitle title={t('common:nav.expenses')} />;
}
