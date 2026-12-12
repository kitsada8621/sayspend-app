import { useTranslation } from 'react-i18next';
import { LANGUAGE_STORAGE_KEY, type Language } from '../utils/language';

export function useLanguage() {
  const { i18n } = useTranslation();

  function setLanguage(language: Language) {
    localStorage.setItem(LANGUAGE_STORAGE_KEY, language);
    void i18n.changeLanguage(language);
  }

  return { language: i18n.language, setLanguage };
}
