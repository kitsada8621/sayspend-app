export const LLM_PROVIDERS = ['openai', 'anthropic', 'gemini', 'openaiCompatible'] as const;

export type LlmProvider = (typeof LLM_PROVIDERS)[number];

export interface LlmSettings {
  provider: LlmProvider;
  baseUrl?: string;
  model: string;
  hasApiKey: boolean;
  apiKeyMasked?: string;
}

export interface LlmSettingsInput {
  provider: LlmProvider;
  baseUrl?: string;
  model: string;
  // Left out to use the stored key.
  apiKey?: string;
}

// The version of the Consent text in the locale files. Raise it together with the text.
export const CONSENT_TEXT_VERSION = '1';

export interface Consent {
  currentVersion: string;
  accepted: boolean;
  acceptedAt?: string;
  withdrawnAt?: string;
}
