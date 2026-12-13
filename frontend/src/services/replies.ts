// The replies that are being streamed. They live outside the components, so that moving
// between pages neither stops nor loses them.
import { postMessage } from '../api/chat';
import type { ChatStatus, Proposal } from '../types/chat';
import { onSessionEnd } from './session';

export interface Reply {
  // Only an accepted message can be stopped: before that the server may or may not keep it.
  accepted: boolean;
  status: ChatStatus;
  text: string;
  proposals: Proposal[];
}

interface Running {
  reply: Reply;
  controller: AbortController;
}

const running = new Map<string, Running>();
// Why the latest reply of a Conversation failed. Empty when the connection was lost.
const failures = new Map<string, string>();
const listeners = new Set<() => void>();
const notify = () => listeners.forEach((listener) => listener());

export function subscribeReplies(listener: () => void) {
  listeners.add(listener);
  return () => void listeners.delete(listener);
}

export function replyOf(conversationId: string) {
  return running.get(conversationId)?.reply;
}

export function failureOf(conversationId: string) {
  return failures.get(conversationId);
}

export function stopReply(conversationId: string) {
  running.get(conversationId)?.controller.abort();
}

// Nothing of one User may show up for the next one on this device.
onSessionEnd(() => {
  running.forEach(({ controller }) => controller.abort());
  failures.clear();
});

/**
 * Sends a message and follows its reply. It fails when the server does not accept the
 * message. After that it reports through the callbacks.
 */
export async function sendMessage(
  conversationId: string,
  content: string,
  // onFinished gets what the model wrote and proposed, also when it was stopped or failed half way.
  { onAccepted, onFinished }: { onAccepted: () => void; onFinished: (text: string, proposals: Proposal[]) => void },
) {
  const controller = new AbortController();
  const current: Running = { reply: { accepted: false, status: 'thinking', text: '', proposals: [] }, controller };
  const update = (changes: Partial<Reply>) => {
    current.reply = { ...current.reply, ...changes };
    notify();
  };
  running.set(conversationId, current);
  failures.delete(conversationId);
  notify();

  let events;
  try {
    events = await postMessage(conversationId, content, controller.signal);
  } catch (error) {
    running.delete(conversationId);
    notify();
    if (controller.signal.aborted) return;
    throw error;
  }
  update({ accepted: true });
  onAccepted();

  let failure: string | undefined;
  let ended = false;
  try {
    for await (const event of events) {
      if (event.type === 'status') update({ status: event.status });
      else if (event.type === 'delta') update({ text: current.reply.text + event.text });
      else if (event.type === 'proposal') update({ proposals: [...current.reply.proposals, event.proposal] });
      else {
        ended = true;
        if (event.type === 'error') failure = event.message;
      }
    }
    // The connection was cut before the reply said how it ended.
    if (!ended && !controller.signal.aborted) failure = '';
  } catch {
    if (!controller.signal.aborted) failure = '';
  }
  running.delete(conversationId);
  if (failure !== undefined) failures.set(conversationId, failure);
  onFinished(current.reply.text, current.reply.proposals);
  notify();
}
