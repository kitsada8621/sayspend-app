// The LLM settings and Consent of the logged-in User.
import { deleteConsent, deleteLlmApiKey, getConsent, getLlmSettings, postConsent, postLlmTest, putLlmSettings } from '../api/llm';
import type { LlmSettingsInput } from '../types/llm';

/** Null when none are saved. */
export async function llmSettings() {
  return (await getLlmSettings()).data ?? null;
}

export async function saveLlmSettings(input: LlmSettingsInput) {
  await putLlmSettings(input);
}

export async function testLlmSettings(input: LlmSettingsInput) {
  await postLlmTest(input);
}

export async function removeLlmApiKey() {
  await deleteLlmApiKey();
}

export async function consentState() {
  const { data } = await getConsent();
  if (!data) throw new Error('consent response without data');
  return data;
}

export async function acceptConsent(version: string) {
  await postConsent(version);
}

export async function withdrawConsent() {
  await deleteConsent();
}
