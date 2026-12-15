import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';
import enCommon from '../locales/en/common.json';
import thCommon from '../locales/th/common.json';
import { detectLanguage, LANGUAGE_STORAGE_KEY, LANGUAGES } from '../utils/language';

i18n.on('languageChanged', (language) => {
  document.documentElement.lang = language;
});

void i18n.use(initReactI18next).init({
  resources: { en: { common: enCommon }, th: { common: thCommon } },
  lng: detectLanguage(localStorage.getItem(LANGUAGE_STORAGE_KEY), navigator.languages),
  supportedLngs: LANGUAGES,
  fallbackLng: 'en',
  defaultNS: 'common',
  interpolation: { escapeValue: false },
});
