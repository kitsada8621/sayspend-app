import type { Consent, LlmSettings, LlmSettingsInput } from '../types/llm';
import { jsonBody, request } from './client';

export function getLlmSettings() {
  return request<LlmSettings>('/llm-settings');
}

export function putLlmSettings(input: LlmSettingsInput) {
  return request<LlmSettings>('/llm-settings', jsonBody('PUT', input));
}

export function postLlmTest(input: LlmSettingsInput) {
  return request<undefined>('/llm-settings/test', jsonBody('POST', input));
}

export function deleteLlmApiKey() {
  return request<undefined>('/llm-settings/api-key', { method: 'DELETE' });
}

export function getConsent() {
  return request<Consent>('/consent');
}

export function postConsent(version: string) {
  return request<Consent>('/consent', jsonBody('POST', { version }));
}

export function deleteConsent() {
  return request<Consent>('/consent', { method: 'DELETE' });
}
