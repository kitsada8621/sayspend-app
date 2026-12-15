import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { listAllLabels, listLabels, removeLabel, saveLabel } from '../services/labels';
import type { LabelKind } from '../types/label';
import { fieldErrorsOf } from './fieldErrors';

export function useLabels(kind: LabelKind, page: number, pageSize: number) {
  return useQuery({
    queryKey: ['labels', kind, page, pageSize],
    queryFn: () => listLabels(kind, page, pageSize),
    // Keeps the list in place while the next page loads.
    placeholderData: keepPreviousData,
    retry: false,
  });
}

export function useAllLabels(kind: LabelKind, enabled = true) {
  return useQuery({ queryKey: ['labels', kind, 'all'], queryFn: () => listAllLabels(kind), retry: false, enabled });
}

// Every change makes the list stale, also a refused one: another tab may have got there first.
function useLabelMutation<Variables>(kind: LabelKind, mutationFn: (variables: Variables) => Promise<void>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn,
    // The Expenses and the Fixed costs show the names of their labels.
    onSettled: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: ['labels', kind] }),
        queryClient.invalidateQueries({ queryKey: ['expenses'] }),
        queryClient.invalidateQueries({ queryKey: ['fixedCost'] }),
      ]),
  });
}

export function useSaveLabel(kind: LabelKind) {
  const mutation = useLabelMutation(kind, ({ id, name }: { id?: string; name: string }) => saveLabel(kind, id, name));
  return { ...mutation, fieldErrors: fieldErrorsOf(mutation.error) };
}

export function useRemoveLabel(kind: LabelKind) {
  return useLabelMutation(kind, (id: string) => removeLabel(kind, id));
}
