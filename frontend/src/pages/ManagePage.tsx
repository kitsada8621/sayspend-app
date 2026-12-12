import Box from '@mui/material/Box';
import Stack from '@mui/material/Stack';
import Tab from '@mui/material/Tab';
import Tabs from '@mui/material/Tabs';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { LabelList } from '../components/LabelList';
import { PageTitle } from '../components/PageTitle';
import type { LabelKind } from '../types/label';

// Fixed Cost and Income get their tabs with their own features.
const TABS: LabelKind[] = ['category', 'paymentMethod'];

export function ManagePage() {
  const { t } = useTranslation();
  const [tab, setTab] = useState<LabelKind>('category');
  const id = useId();

  return (
    <Stack spacing={2}>
      <PageTitle title={t('common:nav.manage')} />
      <Tabs value={tab} onChange={(_, next: LabelKind) => setTab(next)} variant="scrollable" allowScrollButtonsMobile>
        {TABS.map((kind) => (
          <Tab key={kind} value={kind} id={`${id}-${kind}`} aria-controls={`${id}-panel`} label={t(`common:labels.${kind}.tab`)} />
        ))}
      </Tabs>
      <Box role="tabpanel" id={`${id}-panel`} aria-labelledby={`${id}-${tab}`}>
        {/* The key starts each tab on its first page. */}
        <LabelList key={tab} kind={tab} />
      </Box>
    </Stack>
  );
}
