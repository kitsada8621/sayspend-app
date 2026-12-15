import { useAllLabels } from '../hooks/useLabels';
import { ExpenseFormDialog } from './ExpenseFormDialog';

// The Expense form outside the Expenses page. It is mounted only once asked for, so that
// the labels are not loaded for nothing.
export function QuickAddExpense({ open, onClose }: { open: boolean; onClose: () => void }) {
  const categories = useAllLabels('category');
  const paymentMethods = useAllLabels('paymentMethod');

  return (
    <ExpenseFormDialog
      open={open}
      expense={null}
      categories={categories.data ?? []}
      paymentMethods={paymentMethods.data ?? []}
      onClose={onClose}
    />
  );
}
