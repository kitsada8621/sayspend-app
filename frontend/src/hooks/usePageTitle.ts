import { useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { useLocation, useMatch } from 'react-router';
import { ADMIN_PAGES, PAGES } from '../utils/pages';
import { useConversations } from './useChat';

const TITLES = new Map<string, string>([...PAGES, ...ADMIN_PAGES].map(({ to, label }) => [to, label]));

/** The name of the page, or the title of the open Conversation. */
export function usePageTitle() {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const conversationId = useMatch('/chat/:conversationId')?.params.conversationId;
  const list = useConversations();
  const conversation = list.data?.pages.flatMap((page) => page.conversations).find(({ id }) => id === conversationId);

  // The API has no single Conversation, so an old one is looked for on the pages that follow.
  const search = !!conversationId && !conversation && list.hasNextPage && !list.isFetching && !list.isError;
  const { fetchNextPage } = list;
  useEffect(() => {
    if (search) void fetchNextPage();
  }, [search, fetchNextPage]);

  if (conversationId) {
    // Nothing rather than a wrong name while it is not known yet.
    if (!conversation) return list.isPending || list.isError || list.hasNextPage ? '' : t('common:chat.newChat');
    return conversation.title ?? t('common:chat.newChat');
  }
  // Every sub-page of Settings is titled Settings.
  const key = TITLES.get(pathname.startsWith('/settings/') ? '/settings' : pathname);
  return key ? t(key) : '';
}
