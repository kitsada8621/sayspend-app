import { Check, Clock } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { StatusPill } from './StatusPill';

/** The Paid Status of an Expense or an Occurrence. */
export function PaidPill({ paid }: { paid: boolean }) {
  const { t } = useTranslation();
  return <StatusPill muted={!paid} icon={paid ? Check : Clock} label={t(paid ? 'common:expense.paid' : 'common:expense.unpaid')} />;
}
