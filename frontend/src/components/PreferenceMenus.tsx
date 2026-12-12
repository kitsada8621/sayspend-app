import { useColorScheme } from '@mui/material/styles';
import { Languages, SunMoon } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { useLanguage } from '../hooks/useLanguage';
import { LANGUAGES } from '../utils/language';
import { OptionMenu } from './OptionMenu';

const THEME_MODES = ['system', 'light', 'dark'] as const;

export function PreferenceMenus() {
  const { t } = useTranslation();
  const { language, setLanguage } = useLanguage();
  const { mode, setMode } = useColorScheme();

  return (
    <>
      <OptionMenu
        label={t('common:language.label')}
        icon={Languages}
        options={LANGUAGES.map((value) => ({ value, label: t(`common:language.${value}`) }))}
        selected={language}
        onSelect={setLanguage}
      />
      <OptionMenu
        label={t('common:theme.label')}
        icon={SunMoon}
        options={THEME_MODES.map((value) => ({ value, label: t(`common:theme.${value}`) }))}
        selected={mode}
        onSelect={setMode}
      />
    </>
  );
}
