import Box from '@mui/material/Box';
import Typography from '@mui/material/Typography';
import { MessageCircle } from 'lucide-react';
import { useTranslation } from 'react-i18next';

/** What a Conversation without messages shows. */
export function ChatWelcome() {
  const { t } = useTranslation();

  return (
    <Box sx={{ mt: 'auto', mx: 'auto', maxWidth: 550, textAlign: 'center', px: { xs: '5px', sm: '10px' }, py: { xs: '30px', sm: '20px' } }}>
      <Box
        sx={{
          display: 'grid',
          placeItems: 'center',
          width: 54,
          height: 54,
          mx: 'auto',
          mb: '15px',
          borderRadius: '19px',
          bgcolor: 'background.primarySoft',
          color: 'primary.main',
        }}
      >
        <MessageCircle size={23} aria-hidden />
      </Box>
      {/* The page's name in the top bar is the h1. */}
      <Typography component="h2" sx={{ fontSize: { xs: 22, sm: 26 }, fontWeight: 700, lineHeight: 1.35, letterSpacing: '-.5px', mb: 1 }}>
        {t('common:chat.welcome')}
      </Typography>
      <Typography sx={{ fontSize: { xs: 12, sm: 13 }, color: 'text.secondary' }}>{t('common:chat.welcomeHint')}</Typography>
    </Box>
  );
}
