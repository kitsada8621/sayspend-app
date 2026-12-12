// The Conversations of the logged-in User.
import { deleteConversation, getConversations, getMessages, patchConversation, postConversation } from '../api/chat';
import type { Consent, LlmSettings } from '../types/llm';

const CONVERSATION_PAGE_SIZE = 20;
const MESSAGE_PAGE_SIZE = 100;

export async function listConversations(page: number) {
  const { data = [], meta } = await getConversations(page, CONVERSATION_PAGE_SIZE);
  return { conversations: data, page, totalPages: Number(meta?.totalPages ?? 0) };
}

export async function createConversation() {
  const { data } = await postConversation();
  if (!data) throw new Error('conversation response without data');
  return data;
}

export async function renameConversation(id: string, title: string) {
  await patchConversation(id, title.trim());
}

export async function removeConversation(id: string) {
  await deleteConversation(id);
}

async function messagePage(id: string, page: number) {
  const { data = [], meta } = await getMessages(id, page, MESSAGE_PAGE_SIZE);
  return { messages: data, page, totalPages: Number(meta?.totalPages ?? 0) };
}

/** A page of messages, oldest first. Page 0 means the latest one. */
export async function listMessages(id: string, page: number) {
  if (page > 0) return messagePage(id, page);
  const first = await messagePage(id, 1);
  return first.totalPages > 1 ? messagePage(id, first.totalPages) : first;
}

export type ChatLock = 'noSettings' | 'noConsent' | 'unsupported';

/** Why the chat cannot be used, or null. The server decides again on every message. */
export function chatLock(settings: LlmSettings | null, consent: Consent): ChatLock | null {
  if (!settings || (!settings.hasApiKey && settings.provider !== 'openaiCompatible')) return 'noSettings';
  if (!consent.accepted) return 'noConsent';
  if (settings.provider !== 'openai' && settings.provider !== 'openaiCompatible') return 'unsupported';
  return null;
}
