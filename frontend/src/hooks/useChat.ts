import { useInfiniteQuery, useMutation, useQueryClient, type InfiniteData } from '@tanstack/react-query';
import { useState, useSyncExternalStore } from 'react';
import { useTranslation } from 'react-i18next';
import { createConversation, listConversations, listMessages, removeConversation, renameConversation } from '../services/chat';
import { failureOf, replyOf, sendMessage, stopReply, subscribeReplies } from '../services/replies';
import type { ChatMessage } from '../types/chat';
import { fieldErrorsOf } from './fieldErrors';

const CONVERSATIONS_KEY = ['conversations'];
const messagesKey = (id: string) => ['messages', id];

// Long enough for the server to store a stopped reply.
const FRESH_MS = 30_000;

type MessagePage = Awaited<ReturnType<typeof listMessages>>;

// Tells apart the messages added here until the server's own are fetched. Not randomUUID:
// a self-hosted copy may be opened over plain HTTP, where browsers leave it out.
let added = 0;

export function useConversations() {
  return useInfiniteQuery({
    queryKey: CONVERSATIONS_KEY,
    queryFn: ({ pageParam }) => listConversations(pageParam),
    initialPageParam: 1,
    getNextPageParam: ({ page, totalPages }) => (page < totalPages ? page + 1 : undefined),
    retry: false,
  });
}

export function useRenameConversation() {
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: ({ id, title }: { id: string; title: string }) => renameConversation(id, title),
    onSettled: () => queryClient.invalidateQueries({ queryKey: CONVERSATIONS_KEY }),
  });
  return { ...mutation, fieldErrors: fieldErrorsOf(mutation.error) };
}

export function useRemoveConversation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => {
      stopReply(id);
      return removeConversation(id);
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: CONVERSATIONS_KEY }),
  });
}

/** The messages of a Conversation; the latest page is loaded first. */
export function useMessages(id: string | undefined, replying: boolean) {
  return useInfiniteQuery({
    queryKey: messagesKey(id ?? ''),
    queryFn: ({ pageParam }) => listMessages(id ?? '', pageParam),
    initialPageParam: 0,
    getPreviousPageParam: ({ page }) => (page > 1 ? page - 1 : undefined),
    getNextPageParam: ({ page, totalPages }) => (page < totalPages ? page + 1 : undefined),
    // While a reply streams, the server does not have all of it yet.
    enabled: !!id && !replying,
    // Sending keeps the cache up to date. A fetch right after a stop could come before the
    // server has stored the part that was written, and make it disappear.
    staleTime: FRESH_MS,
    retry: false,
  });
}

export function useReply(conversationId: string | undefined) {
  return useSyncExternalStore(subscribeReplies, () => (conversationId ? replyOf(conversationId) : undefined));
}

/** Why the latest reply failed. It outlives the page that sent the message. */
export function useReplyFailure(conversationId: string | undefined) {
  const { t } = useTranslation();
  const failure = useSyncExternalStore(subscribeReplies, () => (conversationId ? failureOf(conversationId) : undefined));
  return failure === undefined ? undefined : failure || t('common:error.unexpected');
}

export function useSendMessage() {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  const [error, setError] = useState<string | null>(null);
  // Covers the time until the server has accepted the message.
  const [starting, setStarting] = useState(false);

  // Adds to the cached messages what the server now has, without asking for it.
  function append(id: string, role: ChatMessage['role'], content: string, proposals?: ChatMessage['proposals']) {
    const message = { id: `local-${++added}`, role, content, proposals, createdAt: new Date().toISOString() };
    queryClient.setQueryData<InfiniteData<MessagePage, number>>(messagesKey(id), (data) => {
      const last = data?.pages.at(-1);
      if (!data || !last) return { pages: [{ messages: [message], page: 1, totalPages: 1 }], pageParams: [0] };
      return { ...data, pages: [...data.pages.slice(0, -1), { ...last, messages: [...last.messages, message] }] };
    });
  }

  /** Sends content, in a new Conversation when there is none yet. */
  async function send(conversationId: string | undefined, content: string, onAccepted: (id: string) => void) {
    const refreshList = () => void queryClient.invalidateQueries({ queryKey: CONVERSATIONS_KEY });
    setError(null);
    setStarting(true);
    let id = conversationId;
    try {
      id ??= (await createConversation()).id;
      const target = id;
      await queryClient.cancelQueries({ queryKey: messagesKey(target) });
      await new Promise<void>((accepted, refused) => {
        sendMessage(target, content, {
          onAccepted: () => {
            append(target, 'user', content);
            refreshList();
            onAccepted(target);
            accepted();
          },
          onFinished: (text, proposals) => {
            if (text || proposals.length > 0) append(target, 'assistant', text, proposals);
            refreshList();
          },
        }).then(() => accepted(), refused);
      });
    } catch (failure) {
      setError(failure instanceof Error ? failure.message : t('common:error.unexpected'));
      // A Conversation that was opened only for this message would stay empty.
      if (!conversationId && id) await removeConversation(id).catch(() => {});
      // The gate may have closed since the page was loaded.
      void queryClient.invalidateQueries({ queryKey: ['consent'] });
      void queryClient.invalidateQueries({ queryKey: ['llm-settings'] });
    } finally {
      setStarting(false);
    }
  }

  return { send, stop: stopReply, starting, error };
}
