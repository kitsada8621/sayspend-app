import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import { useId, type ReactNode } from 'react';

interface SettingsSectionProps {
  title: string;
  // A status pill, opposite the title.
  status?: ReactNode;
  children: ReactNode;
}

export function SettingsSection({ title, status, children }: SettingsSectionProps) {
  const titleId = useId();
  return (
    <Card component="section" aria-labelledby={titleId}>
      <CardContent>
        <Stack spacing={2}>
          <Stack direction="row" spacing={1} sx={{ justifyContent: 'space-between', alignItems: 'center' }}>
            <Typography id={titleId} component="h2" sx={{ fontSize: 14, fontWeight: 700 }}>
              {title}
            </Typography>
            {status}
          </Stack>
          {children}
        </Stack>
      </CardContent>
    </Card>
  );
}
