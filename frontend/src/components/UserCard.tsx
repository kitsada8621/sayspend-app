import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import { Ban, Check, Clock } from 'lucide-react';
import { useId, type ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { User } from '../types/auth';
import { DetailList, DetailRow } from './DetailList';
import { StatusPill } from './StatusPill';

const STATUS_ICONS = { invited: Clock, active: Check, deactivated: Ban };

/** One User of the Admin's list, with the actions against the account. */
export function UserCard({ user, actions }: { user: User; actions?: ReactNode }) {
  const { t } = useTranslation();
  const titleId = useId();

  return (
    <Card component="article" aria-labelledby={titleId} sx={{ display: 'flex', flexDirection: 'column' }}>
      <CardContent sx={{ flexGrow: 1 }}>
        <Typography id={titleId} component="h2" sx={{ fontSize: 14, fontWeight: 700, mb: 1, overflowWrap: 'anywhere' }}>
          {user.email}
        </Typography>
        <DetailList fontSize={13}>
          <DetailRow label={t('common:users.role')}>{t(`common:users.roles.${user.role}`)}</DetailRow>
          <DetailRow label={t('common:users.status')}>
            <StatusPill
              muted={user.status !== 'active'}
              icon={STATUS_ICONS[user.status]}
              label={t(`common:users.statuses.${user.status}`)}
            />
          </DetailRow>
        </DetailList>
      </CardContent>
      {actions && (
        <Stack direction="row" useFlexGap sx={{ flexWrap: 'wrap', justifyContent: 'flex-end', px: 1, pb: 1 }}>
          {actions}
        </Stack>
      )}
    </Card>
  );
}
