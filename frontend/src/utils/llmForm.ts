import type { LlmProvider, LlmSettings, LlmSettingsInput } from '../types/llm';
import { lengthOf } from './lengthOf';

// The API contract's limits, in characters.
const MAX_MODEL_LENGTH = 100;
const MAX_URL_LENGTH = 500;
const MAX_KEY_LENGTH = 500;

export interface LlmFormValues {
  provider: LlmProvider;
  baseUrl: string;
  model: string;
  apiKey: string;
}

const trimUrl = (url: string) => url.trim().replace(/\/+$/, '');

export function llmFormValues(saved: LlmSettings | null): LlmFormValues {
  return { provider: saved?.provider ?? 'openai', baseUrl: saved?.baseUrl ?? '', model: saved?.model ?? '', apiKey: '' };
}

/** Whether a stored key exists that must not go to what the form now says. */
export function keyMustBeReentered(values: LlmFormValues, saved: LlmSettings | null) {
  return !!saved?.hasApiKey && (values.provider !== saved.provider || trimUrl(values.baseUrl) !== (saved.baseUrl ?? ''));
}

export function llmInput({ provider, baseUrl, model, apiKey }: LlmFormValues): LlmSettingsInput {
  return {
    provider,
    model: model.trim(),
    ...(trimUrl(baseUrl) && { baseUrl: trimUrl(baseUrl) }),
    ...(apiKey && { apiKey }),
  };
}

function isWebUrl(value: string) {
  try {
    const url = new URL(value);
    return (url.protocol === 'http:' || url.protocol === 'https:') && !url.username && !url.password && !/[?#]/.test(value);
  } catch {
    return false;
  }
}

/** The i18n key of what is wrong with each field, if anything. */
export function llmErrors(values: LlmFormValues, saved: LlmSettings | null) {
  const errors = new Map<string, string>();
  const url = trimUrl(values.baseUrl);
  if (!url && values.provider === 'openaiCompatible') errors.set('baseUrl', 'common:llm.error.required');
  else if (lengthOf(url) > MAX_URL_LENGTH) errors.set('baseUrl', 'common:llm.error.tooLong');
  else if (url && !isWebUrl(url)) errors.set('baseUrl', 'common:llm.error.url');

  const model = values.model.trim();
  if (!model) errors.set('model', 'common:llm.error.required');
  else if (lengthOf(model) > MAX_MODEL_LENGTH) errors.set('model', 'common:llm.error.tooLong');

  const keyNeeded = keyMustBeReentered(values, saved) || (!saved?.hasApiKey && values.provider !== 'openaiCompatible');
  if (!values.apiKey && keyNeeded) errors.set('apiKey', 'common:llm.error.required');
  else if (values.apiKey.length > MAX_KEY_LENGTH) errors.set('apiKey', 'common:llm.error.tooLong');
  else if (values.apiKey && !/^[!-~]+$/.test(values.apiKey)) errors.set('apiKey', 'common:llm.error.apiKey');
  return errors;
}
