export interface Conversation {
  id: string;
  // Missing until the first message.
  title?: string;
  createdAt: string;
  updatedAt: string;
}

export interface ChatMessage {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  createdAt: string;
}

export type ChatStatus = 'thinking' | 'searching' | 'writing';

export type ChatEvent =
  | { type: 'status'; status: ChatStatus }
  | { type: 'delta'; text: string }
  | { type: 'done'; messageId: string; conversation: Conversation }
  | { type: 'error'; code: string; message: string };
