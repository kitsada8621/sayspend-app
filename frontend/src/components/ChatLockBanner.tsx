import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Stack from '@mui/material/Stack';
import { useTranslation } from 'react-i18next';
import { Link } from 'react-router';
import type { ChatLock } from '../services/chat';

export function ChatLockBanner({ lock, onAdd }: { lock: ChatLock; onAdd: () => void }) {
  const { t } = useTranslation();

  return (
    // A standing explanation, not something that just went wrong.
    <Alert severity="info" role="status">
      {t(`common:chat.locked.${lock}`)}
      <Stack direction="row" useFlexGap spacing={1} sx={{ flexWrap: 'wrap', mt: 1 }}>
        <Button component={Link} to="/settings/assistant" variant="contained" color="accent">
          {t('common:chat.toSettings')}
        </Button>
        <Button variant="outlined" onClick={onAdd}>
          {t('common:chat.addByForm')}
        </Button>
      </Stack>
    </Alert>
  );
}
