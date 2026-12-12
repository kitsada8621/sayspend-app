import Container from '@mui/material/Container';
import Typography from '@mui/material/Typography';
import { useTranslation } from 'react-i18next';

export function ChatPage() {
  const { t } = useTranslation();
  return (
    <Container component="main">
      <Typography variant="h4" component="h1">
        {t('common:app.name')}
      </Typography>
    </Container>
  );
}
