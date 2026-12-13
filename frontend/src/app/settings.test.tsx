import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import i18n from 'i18next';
import { http } from 'msw';
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { apiUrl, failure, loggedIn, success, shell } from '../test/api';
import type { Consent, LlmSettings, LlmSettingsInput } from '../types/llm';
import { App } from './App';
import './i18n';
import { router } from './router';

const server = setupServer(...shell);
beforeAll(() => server.listen({ onUnhandledFrame: 'error' }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

const TEXT = {
  th: {
    settings: 'ตั้งค่า',
    agree: 'ข้าพเจ้ายอมรับ',
    outdated: 'ข้อความความยินยอมมีเวอร์ชันใหม่ กรุณาโหลดหน้าใหม่',
    accept: 'ยอมรับและดำเนินการต่อ',
    withdraw: 'ถอนความยินยอม',
    provider: 'ผู้ให้บริการ',
    compatible: 'OpenAI-compatible / Local',
    baseUrl: 'Base URL',
    model: 'ชื่อโมเดล',
    keyLabel: 'API key',
    showKey: 'แสดง API key',
    test: 'ทดสอบการเชื่อมต่อ',
    tested: 'เชื่อมต่อสำเร็จ',
    save: 'บันทึก',
    saved: 'บันทึกแล้ว',
    change: 'เปลี่ยน',
    remove: 'ลบ key',
    confirmRemove: 'ลบ',
    required: 'กรุณากรอกข้อมูลช่องนี้',
    badUrl: 'กรุณากรอก URL ที่ขึ้นต้นด้วย http หรือ https',
    language: 'ภาษา',
    theme: 'ธีม',
    dark: 'มืด',
    consentTitle: 'ความยินยอม (PDPA)',
    acceptedDay: '1 ธ.ค. 2569',
    accepted: 'ยินยอมแล้ว',
    notAccepted: 'ยังไม่ยินยอม',
    acceptedOn: 'ยอมรับเมื่อ',
    savedKey: 'API key ที่บันทึกไว้',
    other: { button: 'English', heading: 'Settings' },
  },
  en: {
    settings: 'Settings',
    agree: 'I accept',
    outdated: 'There is a new Consent text. Reload the page',
    accept: 'Accept and continue',
    withdraw: 'Withdraw Consent',
    provider: 'Provider',
    compatible: 'OpenAI-compatible / Local',
    baseUrl: 'Base URL',
    model: 'Model name',
    keyLabel: 'API key',
    showKey: 'Show API key',
    test: 'Test connection',
    tested: 'Connection succeeded',
    save: 'Save',
    saved: 'Saved',
    change: 'Change',
    remove: 'Delete key',
    confirmRemove: 'Delete',
    required: 'This field is required',
    badUrl: 'Enter a URL that starts with http or https',
    language: 'Language',
    theme: 'Theme',
    dark: 'Dark',
    consentTitle: 'Consent (PDPA)',
    acceptedDay: 'Dec 1, 2026',
    accepted: 'Accepted',
    notAccepted: 'Not accepted',
    acceptedOn: 'Accepted on',
    savedKey: 'Saved API key',
    other: { button: 'ไทย', heading: 'ตั้งค่า' },
  },
};

const SAVED: LlmSettings = { provider: 'openai', model: 'gpt-x', hasApiKey: true, apiKeyMasked: 'sk-…a1b2' };

describe.each(['th', 'en'] as const)('Settings in %s', (language) => {
  const text = TEXT[language];
  let settings: LlmSettings | undefined;
  let consent: Consent;
  let sent: { method: string; body?: unknown }[];

  beforeEach(async () => {
    settings = undefined;
    consent = { currentVersion: '1', accepted: true, acceptedAt: '2026-12-01T00:00:00Z' };
    sent = [];
    await i18n.changeLanguage(language);
    server.use(
      loggedIn,
      http.get(apiUrl('/consent'), () => success(consent)),
      http.post(apiUrl('/consent'), async ({ request }) => {
        sent.push({ method: 'ACCEPT', body: await request.json() });
        consent = { currentVersion: '1', accepted: true, acceptedAt: '2026-12-12T00:00:00Z' };
        return success(consent);
      }),
      http.delete(apiUrl('/consent'), () => {
        sent.push({ method: 'WITHDRAW' });
        consent = { currentVersion: '1', accepted: false, withdrawnAt: '2026-12-12T00:00:00Z' };
        return success(consent);
      }),
      http.get(apiUrl('/llm-settings'), () => success(settings)),
      http.put(apiUrl('/llm-settings'), async ({ request }) => {
        const body = (await request.json()) as LlmSettingsInput;
        sent.push({ method: 'PUT', body });
        const { apiKey, ...rest } = body;
        const masked = apiKey ? 'sk-…c3d4' : settings?.apiKeyMasked;
        settings = { ...rest, hasApiKey: !!masked, apiKeyMasked: masked };
        return success(settings);
      }),
      http.post(apiUrl('/llm-settings/test'), async ({ request }) => {
        sent.push({ method: 'TEST', body: await request.json() });
        return success();
      }),
      http.delete(apiUrl('/llm-settings/api-key'), () => {
        sent.push({ method: 'DELETE' });
        settings = { ...SAVED, hasApiKey: false, apiKeyMasked: undefined };
        return success();
      }),
    );
    await router.navigate('/');
  });

  async function open() {
    const user = userEvent.setup();
    render(<App />);
    await user.click(await screen.findByRole('link', { name: text.settings }));
    await screen.findByRole('region', { name: 'LLM' });
    return user;
  }

  const input = (label: string) => screen.getByLabelText(label, { selector: 'input' }) as HTMLInputElement;
  // The Account section has a Save button of its own.
  const button = (name: string) =>
    (name === text.save ? within(screen.getByRole('region', { name: 'LLM' })) : screen).getByRole<HTMLButtonElement>('button', {
      name,
    });

  it('saves nothing before the Consent is accepted', async () => {
    consent = { currentVersion: '1', accepted: false };
    const user = await open();

    expect(button(text.save).disabled).toBe(true);
    expect(button(text.test).disabled).toBe(true);
    expect(button(text.accept).disabled).toBe(true);
    await user.click(screen.getByRole('checkbox', { name: text.agree }));
    await user.click(button(text.accept));

    await waitFor(() => expect(button(text.save).disabled).toBe(false));
    expect(sent).toEqual([{ method: 'ACCEPT', body: { version: '1' } }]);

    await user.click(button(text.withdraw));
    await waitFor(() => expect(button(text.save).disabled).toBe(true));
    expect(sent.at(-1)).toEqual({ method: 'WITHDRAW' });
  });

  it('shows the Consent as a status pill, and what is stored as label and value rows', async () => {
    settings = SAVED;
    const user = await open();
    const consentCard = within(screen.getByRole('region', { name: text.consentTitle }));
    const llm = within(screen.getByRole('region', { name: 'LLM' }));
    const rows = (card: typeof llm) =>
      card.queryAllByRole('term').map((term) => [term.textContent, term.nextElementSibling?.textContent]);

    expect(consentCard.getByTestId('status-pill').textContent).toBe(text.accepted);
    expect(rows(consentCard)).toEqual([[text.acceptedOn, text.acceptedDay]]);
    expect(rows(llm)).toEqual([[text.savedKey, 'sk-…a1b2']]);

    await user.click(button(text.withdraw));
    await waitFor(() => expect(consentCard.getByTestId('status-pill').textContent).toBe(text.notAccepted));
    expect(rows(consentCard)).toEqual([]);
  });

  it('accepts no Consent text that it does not show', async () => {
    consent = { currentVersion: '2', accepted: false };
    await open();

    expect(screen.getByText(text.outdated)).toBeTruthy();
    expect(screen.queryByRole('checkbox', { name: text.agree })).toBeNull();
  });

  it('checks the fields, tests the connection, then saves and masks the key', async () => {
    const user = await open();

    await user.click(screen.getByRole('combobox', { name: text.provider }));
    await user.click(screen.getByRole('option', { name: text.compatible }));
    await user.click(button(text.save));
    expect(screen.getAllByText(text.required)).toHaveLength(2);
    await user.type(input(text.baseUrl), 'ftp://x');
    await user.click(button(text.test));
    expect(screen.getByText(text.badUrl)).toBeTruthy();
    expect(sent).toEqual([]);

    await user.clear(input(text.baseUrl));
    await user.type(input(text.baseUrl), 'http://localhost:11434/v1');
    await user.type(input(text.model), 'llama3');
    await user.type(input(text.keyLabel), 'sk-secret-0000c3d4');
    expect(input(text.keyLabel).type).toBe('password');
    await user.click(button(text.showKey));
    expect(input(text.keyLabel).type).toBe('text');

    await user.click(button(text.test));
    expect(await screen.findByText(text.tested)).toBeTruthy();
    await user.click(button(text.save));
    expect(await screen.findByText(text.saved)).toBeTruthy();

    const body = { provider: 'openaiCompatible', baseUrl: 'http://localhost:11434/v1', model: 'llama3', apiKey: 'sk-secret-0000c3d4' };
    expect(sent).toEqual([
      { method: 'TEST', body },
      { method: 'PUT', body },
    ]);
    expect(await screen.findByText('sk-…c3d4')).toBeTruthy();
    expect(screen.queryByLabelText(text.keyLabel, { selector: 'input' })).toBeNull();
  });

  it('keeps the saved key unless the User changes it', async () => {
    settings = SAVED;
    const user = await open();
    expect(await screen.findByText('sk-…a1b2')).toBeTruthy();

    await user.click(button(text.save));
    await screen.findByText(text.saved);
    expect(sent).toEqual([{ method: 'PUT', body: { provider: 'openai', model: 'gpt-x' } }]);

    await user.click(button(text.change));
    await user.type(input(text.keyLabel), 'sk-secret-0000c3d4');
    await user.click(button(text.save));
    expect(await screen.findByText('sk-…c3d4')).toBeTruthy();
    expect(sent.at(-1)?.body).toEqual({ provider: 'openai', model: 'gpt-x', apiKey: 'sk-secret-0000c3d4' });
  });

  it('asks for the key again when it would go somewhere else, and shows a refusal', async () => {
    settings = SAVED;
    const user = await open();
    await screen.findByText('sk-…a1b2');

    await user.type(input(text.baseUrl), 'https://proxy.example/v1');
    await user.click(button(text.test));
    expect(screen.getByText(text.required)).toBeTruthy();
    expect(sent).toEqual([]);

    server.use(http.post(apiUrl('/llm-settings/test'), () => failure(422, 'BUSINESS_RULE_VIOLATION', 'server says no')));
    await user.type(input(text.keyLabel), 'sk-wrong');
    await user.click(button(text.test));
    expect(await screen.findByText('server says no')).toBeTruthy();

    server.use(
      http.post(apiUrl('/llm-settings/test'), () =>
        failure(400, 'VALIDATION_ERROR', 'invalid', [{ field: 'model', message: 'server says bad model' }]),
      ),
    );
    await user.click(button(text.test));
    expect(await screen.findByText('server says bad model')).toBeTruthy();
  });

  it('deletes the key only after a confirmation', async () => {
    settings = SAVED;
    const user = await open();

    await user.click(await screen.findByRole('button', { name: text.remove }));
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: text.confirmRemove }));

    await waitFor(() => expect(screen.queryByText('sk-…a1b2')).toBeNull());
    expect(await screen.findByLabelText(text.keyLabel, { selector: 'input' })).toBeTruthy();
    expect(sent).toEqual([{ method: 'DELETE' }]);
  });

  it('shows why nothing could be loaded', async () => {
    server.use(http.get(apiUrl('/llm-settings'), () => failure(500, 'INTERNAL_ERROR', 'server is down')));
    const user = userEvent.setup();
    render(<App />);
    await user.click(await screen.findByRole('link', { name: text.settings }));

    expect(await screen.findByText('server is down')).toBeTruthy();
  });

  it('switches the theme and the language', async () => {
    const user = await open();

    await user.click(within(screen.getByRole('group', { name: text.theme })).getByRole('button', { name: text.dark }));
    expect(document.documentElement.classList.contains('dark')).toBe(true);
    await user.click(within(screen.getByRole('group', { name: text.language })).getByRole('button', { name: text.other.button }));
    expect(await screen.findByRole('heading', { level: 1, name: text.other.heading })).toBeTruthy();
    expect(localStorage.getItem('language')).toBe(language === 'th' ? 'en' : 'th');
  });
});
