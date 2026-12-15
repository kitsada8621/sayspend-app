import { useTranslation } from 'react-i18next';
import { DisplaySettings } from '../components/DisplaySettings';
import { SettingsSection } from '../components/SettingsSection';

export function DisplaySettingsPage() {
  const { t } = useTranslation();
  return (
    <SettingsSection title={t('common:settings.display')}>
      <DisplaySettings />
    </SettingsSection>
  );
}
