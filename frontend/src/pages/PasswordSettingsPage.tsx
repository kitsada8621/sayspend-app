import { useTranslation } from 'react-i18next';
import { ChangePasswordForm } from '../components/ChangePasswordForm';
import { SettingsSection } from '../components/SettingsSection';

export function PasswordSettingsPage() {
  const { t } = useTranslation();
  return (
    <SettingsSection title={t('common:settings.password')}>
      <ChangePasswordForm />
    </SettingsSection>
  );
}
