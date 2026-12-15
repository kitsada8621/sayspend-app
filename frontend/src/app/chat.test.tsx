import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { apiUrl, failure, loggedIn, success } from '../test/api';
import type { ChatMessage, Conversation } from '../types/chat';
import type { Consent, LlmSettings } from '../types/llm';
import { App } from './App';
import './i18n';
import { router } from './router';

const server = setupServer();
beforeAll(() => {
  server.listen({ onUnhandledFrame: 'error' });
  // jsdom has none. In current Chromium it returns a promise, which an effect must not pass on.
  Element.prototype.scrollIntoView = () => Promise.resolve();
});
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

const TEXT = {
  th: {
    prompt: 'เดือนนี้ใช้ไปเท่าไหร่',
    input: 'พิมพ์ข้อความ',
    stop: 'หยุด',
    searching: 'กำลังค้นข้อมูล…',
    newChat: 'แชตใหม่',
    start: 'เริ่มบทสนทนาใหม่',
    history: 'ประวัติการสนทนา',
    menu: (title: string) => `ตัวเลือกของ ${title}`,
    rename: 'เปลี่ยนชื่อ',
    remove: 'ลบ',
    title: 'ชื่อบทสนทนา',
    save: 'บันทึก',
    noSettings: 'ยังไม่ได้ตั้งค่า LLM จึงใช้แชตไม่ได้',
    noConsent: 'ยังไม่ได้ยอมรับความยินยอม จึงใช้แชตไม่ได้',
    toSettings: 'ตั้งค่า API key',
    addByForm: 'เพิ่มรายการผ่านฟอร์ม',
    addTitle: 'เพิ่มรายจ่าย',
    earlier: 'ดูข้อความก่อนหน้า',
    more: 'ดูบทสนทนาเพิ่ม',
    privacy: 'บทสนทนาส่วนตัวของคุณ',
    welcome: 'วันนี้อยากจัดการเรื่องอะไรดี?',
    prompts: ['เดือนนี้ใช้ไปเท่าไหร่', 'เพิ่มค่ากาแฟ 65 บาท', 'เดือนหน้าจะเหลือเท่าไหร่', 'เดือนนี้จ่ายอะไรไปบ้าง'],
    send: 'ส่ง',
    you: 'คุณ',
    assistant: 'ผู้ช่วยการเงิน',
    times: ['09:32', '14:05'],
    disclaimer: 'ผู้ช่วย AI อาจแสดงข้อมูลคลาดเคลื่อน โปรดตรวจสอบก่อนยืนยันรายการทางการเงิน',
  },
  en: {
    prompt: 'How much have I spent this month?',
    input: 'Type a message',
    stop: 'Stop',
    searching: 'Looking up your data…',
    newChat: 'New chat',
    start: 'Start a new conversation',
    history: 'Conversation history',
    menu: (title: string) => `Options for ${title}`,
    rename: 'Rename',
    remove: 'Delete',
    title: 'Conversation title',
    save: 'Save',
    noSettings: 'The LLM is not set up, so chat cannot be used',
    noConsent: 'Consent is not accepted, so chat cannot be used',
    toSettings: 'Set up the API key',
    addByForm: 'Add by form',
    addTitle: 'Add Expense',
    earlier: 'Show earlier messages',
    more: 'Show more conversations',
    privacy: 'Your private conversation',
    welcome: 'What would you like to sort out today?',
    prompts: [
      'How much have I spent this month?',
      'Add 65 baht for coffee',
      'How much will I have left next month?',
      'What did I spend on this month?',
    ],
    send: 'Send',
    you: 'You',
    assistant: 'Finance assistant',
    times: ['09:32 AM', '02:05 PM'],
    disclaimer:
      'The AI assistant can get information wrong. Please check before you confirm a financial record.',
  },
};

const frame = (event: object) => new TextEncoder().encode(`event: x\ndata: ${JSON.stringify(event)}\n\n: ping\n\n`);

// A reply stream that the test feeds.
function replyStream() {
  let out!: ReadableStreamDefaultController<Uint8Array>;
  const state = { cancelled: false };
  const stream = new ReadableStream<Uint8Array>({
    start: (controller) => void (out = controller),
    cancel: () => void (state.cancelled = true),
  });
  return {
    state,
    response: () => new HttpResponse(stream, { headers: { 'Content-Type': 'text/event-stream' } }),
    emit: (...events: object[]) => events.forEach((event) => out.enqueue(frame(event))),
    close: () => out.close(),
  };
}

const paged = (data: unknown[], page = 1, totalItems = data.length, pageSize = 100) =>
  HttpResponse.json({
    status: 200,
    code: 'SUCCESS',
    message: 'OK',
    data,
    meta: { page, pageSize, totalItems, totalPages: Math.ceil(totalItems / pageSize) },
    traceId: 't',
  });

const conversation = (id: string, title?: string): Conversation => ({
  id,
  title,
  createdAt: '2026-12-10T03:00:00Z',
  updatedAt: '2026-12-11T03:00:00Z',
});

const message = (id: string, role: ChatMessage['role'], content: string): ChatMessage => ({
  id,
  role,
  content,
  createdAt: '2026-12-11T03:00:00Z',
});

describe.each(['th', 'en'] as const)('Chat in %s', (language) => {
  const text = TEXT[language];
  let settings: LlmSettings | undefined;
  let consent: Consent;
  let conversations: Conversation[];
  let history: ChatMessage[];
  let sent: { method: string; body?: unknown }[];
  let reply: ReturnType<typeof replyStream>;
  // The app keeps its cache between renders, so every test has a Conversation of its own.
  let first: string;

  beforeEach(async () => {
    settings = { provider: 'openaiCompatible', baseUrl: 'http://localhost:11434/v1', model: 'm', hasApiKey: false };
    consent = { currentVersion: '1', accepted: true };
    conversations = [];
    history = [];
    sent = [];
    reply = replyStream();
    first = crypto.randomUUID();
    await i18n.changeLanguage(language);
    server.use(
      loggedIn,
      http.get(apiUrl('/consent'), () => success(consent)),
      http.get(apiUrl('/llm-settings'), () => success(settings)),
      http.get(apiUrl('/categories'), () => paged([])),
      http.get(apiUrl('/payment-methods'), () => paged([])),
      http.get(apiUrl('/conversations'), () => paged(conversations, 1, conversations.length, 20)),
      http.post(apiUrl('/conversations'), () => {
        sent.push({ method: 'CREATE' });
        conversations = [conversation(first)];
        return success(conversations[0]);
      }),
      http.patch(apiUrl('/conversations/:id'), async ({ request, params }) => {
        const body = (await request.json()) as { title: string };
        sent.push({ method: 'PATCH', body });
        conversations = conversations.map((c) => (c.id === params.id ? { ...c, ...body } : c));
        return success(conversations[0]);
      }),
      http.delete(apiUrl('/conversations/:id'), ({ params }) => {
        sent.push({ method: 'DELETE', body: params.id });
        conversations = conversations.filter((c) => c.id !== params.id);
        return success();
      }),
      http.get(apiUrl('/conversations/:id/messages'), () => paged(history)),
      http.post(apiUrl('/conversations/:id/messages'), async ({ request }) => {
        sent.push({ method: 'SEND', body: await request.json() });
        return reply.response();
      }),
    );
    await router.navigate('/');
  });

  async function open() {
    const user = userEvent.setup();
    render(<App />);
    await screen.findByRole('textbox', { name: text.input });
    return user;
  }

  const input = () => screen.getByRole<HTMLTextAreaElement>('textbox', { name: text.input });
  const ready = () => waitFor(() => expect(input().disabled).toBe(false));

  it('welcomes with example prompts and streams the answer as Markdown with a table', async () => {
    const user = await open();
    await ready();

    await user.click(screen.getByRole('button', { name: text.prompt }));
    await waitFor(() => expect(sent).toEqual([{ method: 'CREATE' }, { method: 'SEND', body: { content: text.prompt } }]));
    reply.emit({ type: 'status', status: 'searching' });
    await waitFor(() => expect(router.state.location.pathname).toBe(`/chat/${first}`));
    expect(await screen.findByText(text.searching)).toBeTruthy();
    reply.emit(
      { type: 'status', status: 'writing' },
      { type: 'delta', text: '| item | baht |\n|---|---|\n| coffee | **65** |\n\n' },
      { type: 'delta', text: '![x](http://evil.example/?q=1) [link](http://evil.example) <img src=x>' },
    );
    const table = await screen.findByRole('table');
    expect(within(table).getByRole('cell', { name: '65' }).querySelector('strong')).toBeTruthy();
    // Nothing the model writes can make the browser call another site.
    expect(document.querySelector('img')).toBeNull();
    expect(screen.queryByRole('link', { name: 'link' })).toBeNull();

    conversations = [conversation(first, text.prompt)];
    reply.emit({ type: 'done', messageId: 'm2', conversation: conversations[0] });
    reply.close();
    await waitFor(() => expect(screen.queryByRole('button', { name: text.stop })).toBeNull());
    expect(screen.getByRole('table')).toBeTruthy();
    expect(await within(screen.getByRole('navigation', { name: text.history })).findByText(text.prompt)).toBeTruthy();
  });

  it('shows the welcome, the prompts and the disclaimer until a message is sent', async () => {
    const user = await open();
    await ready();

    expect(screen.getByText(text.privacy)).toBeTruthy();
    expect(screen.getByRole('heading', { name: text.welcome })).toBeTruthy();
    expect(screen.getByText(text.disclaimer)).toBeTruthy();
    for (const prompt of text.prompts) expect(screen.getByRole('button', { name: prompt })).toBeTruthy();
    // Icon only, so its name is not written on it.
    const send = screen.getByRole<HTMLButtonElement>('button', { name: text.send });
    expect(send.textContent).toBe('');
    expect(send.disabled).toBe(true);

    await user.type(input(), 'hi');
    await user.click(send);
    reply.emit({ type: 'status', status: 'thinking' });
    await waitFor(() => expect(router.state.location.pathname).toBe(`/chat/${first}`));

    await waitFor(() => expect(screen.queryByRole('button', { name: text.prompts[0] })).toBeNull());
    for (const prompt of text.prompts) expect(screen.queryByRole('button', { name: prompt })).toBeNull();
    expect(screen.queryByRole('heading', { name: text.welcome })).toBeNull();
    expect(screen.getByText(text.disclaimer)).toBeTruthy();
    expect((await screen.findByRole('button', { name: text.stop })).textContent).toBe('');
    // The reply being written already says who writes it.
    expect(screen.getByText(text.assistant)).toBeTruthy();
    reply.close();
  });

  it('shows who sent each message and when', async () => {
    conversations = [conversation(first, 'Old')];
    const at = (hour: number, minute: number) => new Date(2026, 11, 11, hour, minute).toISOString();
    history = [
      { ...message('m1', 'user', 'a question'), createdAt: at(9, 32) },
      { ...message('m2', 'assistant', 'an answer'), createdAt: at(14, 5) },
    ];
    const user = await open();
    await user.click(await screen.findByRole('link', { name: /Old/ }));

    const [question, answer] = await screen.findAllByRole('article');
    for (const [shown, sender, time, content] of [
      [question, text.you, text.times[0], 'a question'],
      [answer, text.assistant, text.times[1], 'an answer'],
    ] as const) {
      expect(within(shown).getByText(sender)).toBeTruthy();
      expect(within(shown).getByText(time)).toBeTruthy();
      expect(within(shown).getByText(content)).toBeTruthy();
      expect(shown.querySelector('.MuiAvatar-root')).toBeTruthy();
    }
    expect(screen.queryByRole('button', { name: text.prompts[0] })).toBeNull();
  });

  it('sends with Enter, keeps a line break with Shift+Enter, and stops on request', async () => {
    const user = await open();
    await ready();

    await user.type(input(), 'one{Shift>}{Enter}{/Shift}two{Enter}');
    await waitFor(() => expect(sent.at(-1)).toEqual({ method: 'SEND', body: { content: 'one\ntwo' } }));
    reply.emit({ type: 'delta', text: 'half an answer' });
    expect(await screen.findByText('half an answer')).toBeTruthy();
    await waitFor(() => expect(input().value).toBe(''));

    await user.click(screen.getByRole('button', { name: text.stop }));

    await waitFor(() => expect(screen.queryByRole('button', { name: text.stop })).toBeNull());
    expect(reply.state.cancelled).toBe(true);
    expect(screen.getByText('half an answer')).toBeTruthy();
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('keeps showing why the first reply of a new chat failed', async () => {
    const user = await open();
    await ready();

    await user.type(input(), 'hi{Enter}');
    await waitFor(() => expect(sent).toHaveLength(2));
    reply.emit({ type: 'status', status: 'thinking' });
    await waitFor(() => expect(router.state.location.pathname).toBe(`/chat/${first}`));
    reply.emit({ type: 'error', code: 'BUSINESS_RULE_VIOLATION', message: 'provider refused' });
    reply.close();

    expect(await screen.findByText('provider refused')).toBeTruthy();
  });

  it('leaves the page of the only Conversation when it is deleted', async () => {
    conversations = [conversation(first, 'Only')];
    const user = await open();
    await user.click(await screen.findByRole('link', { name: /Only/ }));
    await waitFor(() => expect(router.state.location.pathname).toBe(`/chat/${first}`));

    await user.click(screen.getByRole('button', { name: text.menu('Only') }));
    await user.click(screen.getByRole('menuitem', { name: text.remove }));
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: text.remove }));

    await waitFor(() => expect(router.state.location.pathname).toBe('/'));
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('shows what the server refuses and what fails while answering', async () => {
    conversations = [conversation(first, 'Old')];
    history = [message('m1', 'user', 'earlier question')];
    const user = await open();
    await user.click(await screen.findByRole('link', { name: /Old/ }));
    expect(await screen.findByText('earlier question')).toBeTruthy();
    await ready();

    server.use(http.post(apiUrl('/conversations/:id/messages'), () => failure(403, 'FORBIDDEN', 'server says locked'), { once: true }));
    await user.type(input(), 'again{Enter}');
    expect(await screen.findByText('server says locked')).toBeTruthy();
    // What was typed is not lost.
    await ready();
    expect(input().value).toBe('again');

    await user.type(input(), '{Enter}');
    await waitFor(() => expect(sent).toHaveLength(1));
    reply.emit({ type: 'error', code: 'BUSINESS_RULE_VIOLATION', message: 'provider refused' });
    reply.close();
    expect(await screen.findByText('provider refused')).toBeTruthy();
    expect(screen.getByText('again')).toBeTruthy();
    expect(screen.queryByText('server says locked')).toBeNull();
  });

  it('loads earlier messages and more conversations on request', async () => {
    server.use(
      http.get(apiUrl('/conversations'), ({ request }) => {
        const page = Number(new URL(request.url).searchParams.get('page'));
        return paged([conversation(page === 1 ? first : `second-${first}`, `Talk ${page}`)], page, 21, 20);
      }),
      http.get(apiUrl(`/conversations/${first}/messages`), ({ request }) => {
        const page = Number(new URL(request.url).searchParams.get('page'));
        return paged([message(`m${page}`, 'user', `from page ${page}`)], page, 101);
      }),
    );
    const user = await open();

    await user.click(await screen.findByRole('link', { name: /Talk 1/ }));
    expect(await screen.findByText('from page 2')).toBeTruthy();
    expect(screen.queryByText('from page 1')).toBeNull();
    await user.click(screen.getByRole('button', { name: text.earlier }));
    expect(await screen.findByText('from page 1')).toBeTruthy();

    await user.click(screen.getByRole('button', { name: text.more }));
    expect(await screen.findByRole('link', { name: /Talk 2/ })).toBeTruthy();
  });

  it('renames and deletes from the sidebar, and starts a new chat', async () => {
    conversations = [conversation(first, 'Old'), conversation('c2')];
    const user = await open();

    await user.click(await screen.findByRole('button', { name: text.menu('Old') }));
    await user.click(screen.getByRole('menuitem', { name: text.rename }));
    const field = within(screen.getByRole('dialog')).getByRole('textbox', { name: text.title });
    await user.clear(field);
    await user.type(field, ' Food ');
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: text.save }));
    expect(await screen.findByRole('link', { name: /Food/ })).toBeTruthy();
    // A Conversation without a message yet has no title.
    expect(screen.getByRole('button', { name: text.menu(text.newChat) })).toBeTruthy();

    await user.click(screen.getByRole('link', { name: /Food/ }));
    await waitFor(() => expect(router.state.location.pathname).toBe(`/chat/${first}`));
    await user.click(screen.getByRole('button', { name: text.menu('Food') }));
    await user.click(screen.getByRole('menuitem', { name: text.remove }));
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: text.remove }));
    await waitFor(() => expect(screen.queryByRole('link', { name: /Food/ })).toBeNull());
    await waitFor(() => expect(router.state.location.pathname).toBe('/'));
    expect(sent).toEqual([
      { method: 'PATCH', body: { title: 'Food' } },
      { method: 'DELETE', body: first },
    ]);

    await router.navigate('/chat/c2');
    await user.click(await screen.findByRole('link', { name: text.start }));
    await waitFor(() => expect(router.state.location.pathname).toBe('/'));
  });

  it.each([
    ['nothing is set up', 'noSettings'],
    ['the Consent is withdrawn', 'noConsent'],
  ] as const)('locks the input while %s', async (_, reason) => {
    if (reason === 'noSettings') settings = undefined;
    else consent = { currentVersion: '1', accepted: false };
    const user = await open();

    expect(await screen.findByText(text[reason])).toBeTruthy();
    expect(input().disabled).toBe(true);
    expect(screen.getByRole<HTMLButtonElement>('button', { name: text.prompt }).disabled).toBe(true);
    expect(screen.getByRole('link', { name: text.toSettings }).getAttribute('href')).toBe('/settings/assistant');

    await user.click(screen.getByRole('button', { name: text.addByForm }));
    expect(within(screen.getByRole('dialog')).getByRole('heading', { name: text.addTitle })).toBeTruthy();
  });

  it.each(['anthropic', 'gemini'] as const)('opens the input for %s', async (provider) => {
    settings = { provider, model: 'm', hasApiKey: true };
    await open();

    await ready();
  });
});
