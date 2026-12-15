import { useMutation, useQueryClient, type InfiniteData } from '@tanstack/react-query';
import { resolveProposal } from '../services/proposals';
import type { ChatMessage, Proposal, ProposalConfirmation } from '../types/chat';
import type { RecurringKind } from '../types/recurring';
import { fieldErrorsOf } from './fieldErrors';
import { MONTH_SUMMARY_KEY } from './useMonthSummary';
import { OCCURRENCES_KEY } from './useOccurrences';

type Pages = InfiniteData<{ messages: ChatMessage[] }>;

interface Decision {
  decision: 'confirm' | 'cancel';
  body?: ProposalConfirmation;
}

export function useResolveProposal(id: string) {
  const queryClient = useQueryClient();

  // The cards are part of the cached messages.
  function show(resolved: Proposal) {
    queryClient.setQueriesData<Pages>({ queryKey: ['messages'] }, (data) =>
      data && {
        ...data,
        pages: data.pages.map((page) => ({
          ...page,
          messages: page.messages.map((message) =>
            message.proposals?.some((p) => p.id === resolved.id)
              ? { ...message, proposals: message.proposals.map((p) => (p.id === resolved.id ? resolved : p)) }
              : message,
          ),
        })),
      },
    );
  }

  const mutation = useMutation({
    mutationFn: ({ decision, body }: Decision) => resolveProposal(id, decision, body),
    onSuccess: (resolved) => {
      show(resolved);
      if (resolved.status !== 'confirmed') return;
      const recurring: RecurringKind[] = ['income', 'fixedCost'];
      for (const key of ['expenses', MONTH_SUMMARY_KEY, OCCURRENCES_KEY, 'dashboard', 'labels', ...recurring]) {
        void queryClient.invalidateQueries({ queryKey: [key] });
      }
    },
    // Another tab or device may have resolved it.
    onError: (error) => {
      if ((error as { status?: number }).status === 409) void queryClient.invalidateQueries({ queryKey: ['messages'] });
    },
  });
  // The form knows its fields by their own names.
  const fieldErrors = new Map(
    [...fieldErrorsOf(mutation.error)].map(([field, message]) => [
      field.startsWith('newCategory.') ? 'categoryId' : field.replace(/^after\./, ''),
      message,
    ]),
  );
  return { ...mutation, fieldErrors };
}
