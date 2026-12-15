import Box from '@mui/material/Box';
import Typography from '@mui/material/Typography';
import { Wallet } from 'lucide-react';
import { useTranslation } from 'react-i18next';

/** The app's icon, name and subtitle. */
export function Brand({ nameAs = 'p' }: { nameAs?: 'h1' | 'p' }) {
  const { t } = useTranslation();

  return (
    <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.125 }}>
      <Box
        sx={{
          display: 'grid',
          placeItems: 'center',
          width: 38,
          height: 38,
          borderRadius: '14px',
          bgcolor: 'primary.main',
          color: 'primary.contrastText',
        }}
      >
        <Wallet size={19} />
      </Box>
      <Box>
        <Typography component={nameAs} sx={{ m: 0, fontSize: 18, fontWeight: 700, letterSpacing: '-.4px', lineHeight: 1.3 }}>
          {t('common:app.name')}
        </Typography>
        <Typography sx={{ fontSize: 12, color: 'text.secondary' }}>{t('common:app.subtitle')}</Typography>
      </Box>
    </Box>
  );
}
