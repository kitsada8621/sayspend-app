import { useTranslation } from 'react-i18next';
import { DetailList, DetailRow } from '../components/DetailList';
import { ProfileForm } from '../components/ProfileForm';
import { SettingsSection } from '../components/SettingsSection';
import { useSession } from '../hooks/useSession';

export function ProfileSettingsPage() {
  const { t } = useTranslation();
  const session = useSession();
  if (session.status !== 'authenticated') return null;

  return (
    <SettingsSection title={t('common:settings.profile')}>
      <DetailList>
        <DetailRow label={t('common:auth.email')}>{session.user.email}</DetailRow>
      </DetailList>
      <ProfileForm displayName={session.user.displayName ?? ''} />
    </SettingsSection>
  );
}
