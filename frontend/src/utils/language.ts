export const LANGUAGES = ['th', 'en'] as const;

export type Language = (typeof LANGUAGES)[number];

export const LANGUAGE_STORAGE_KEY = 'language';

function isLanguage(value: string | null): value is Language {
  return LANGUAGES.some((language) => language === value);
}

// The User's own choice wins. Otherwise the browser decides: Thai if it is Thai, else English.
export function detectLanguage(chosen: string | null, browserLanguages: readonly string[]): Language {
  if (isLanguage(chosen)) return chosen;
  return browserLanguages[0]?.toLowerCase().startsWith('th') ? 'th' : 'en';
}
