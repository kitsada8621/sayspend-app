import type { ChatEvent, ChatMessage, Conversation } from '../types/chat';
import { jsonBody, request, requestStream } from './client';

export function getConversations(page: number, pageSize: number) {
  return request<Conversation[]>(`/conversations?page=${page}&pageSize=${pageSize}`);
}

export function postConversation() {
  return request<Conversation>('/conversations', { method: 'POST' });
}

export function patchConversation(id: string, title: string) {
  return request<Conversation>(`/conversations/${id}`, jsonBody('PATCH', { title }));
}

export function deleteConversation(id: string) {
  return request<undefined>(`/conversations/${id}`, { method: 'DELETE' });
}

export function getMessages(id: string, page: number, pageSize: number) {
  return request<ChatMessage[]>(`/conversations/${encodeURIComponent(id)}/messages?page=${page}&pageSize=${pageSize}`);
}

/** Sends a message. It resolves once the server has accepted it, with the events of the reply. */
export async function postMessage(id: string, content: string, signal: AbortSignal) {
  const body = await requestStream(`/conversations/${encodeURIComponent(id)}/messages`, {
    ...jsonBody('POST', { content }),
    signal,
  });
  return readEvents(body, signal);
}

async function* readEvents(body: ReadableStream<Uint8Array>, signal: AbortSignal): AsyncGenerator<ChatEvent> {
  const reader = body.getReader();
  // Cancelling closes the connection, which tells the server to stop.
  const cancel = () => void reader.cancel().catch(() => {});
  signal.addEventListener('abort', cancel);
  const decoder = new TextDecoder();
  let pending = '';
  try {
    while (!signal.aborted) {
      const { done, value } = await reader.read();
      if (done) return;
      pending += decoder.decode(value, { stream: true });
      const frames = pending.split('\n\n');
      pending = frames.pop() ?? '';
      for (const frame of frames) {
        // Frames without data only keep the connection alive.
        const data = frame.split('\n').find((line) => line.startsWith('data: '));
        if (data) yield JSON.parse(data.slice('data: '.length)) as ChatEvent;
      }
    }
  } finally {
    signal.removeEventListener('abort', cancel);
    cancel();
  }
}
