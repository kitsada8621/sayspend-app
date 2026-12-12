import Box from '@mui/material/Box';
import Stack from '@mui/material/Stack';
import Tab from '@mui/material/Tab';
import Tabs from '@mui/material/Tabs';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { IncomeList } from '../components/IncomeList';
import { LabelList } from '../components/LabelList';
import { PageTitle } from '../components/PageTitle';
import type { LabelKind } from '../types/label';

// Fixed Cost gets its tab with its own feature.
const TABS = ['income', 'category', 'paymentMethod'] as const;
type ManageTab = 'income' | LabelKind;

export function ManagePage() {
  const { t } = useTranslation();
  const [tab, setTab] = useState<ManageTab>('income');
  const id = useId();

  return (
    <Stack spacing={2}>
      <PageTitle title={t('common:nav.manage')} />
      <Tabs value={tab} onChange={(_, next: ManageTab) => setTab(next)} variant="scrollable" allowScrollButtonsMobile>
        {TABS.map((value) => (
          <Tab
            key={value}
            value={value}
            id={`${id}-${value}`}
            aria-controls={`${id}-panel`}
            label={t(value === 'income' ? 'common:income.tab' : `common:labels.${value}.tab`)}
          />
        ))}
      </Tabs>
      <Box role="tabpanel" id={`${id}-panel`} aria-labelledby={`${id}-${tab}`}>
        {/* The key starts each tab on its first page. */}
        {tab === 'income' ? <IncomeList /> : <LabelList key={tab} kind={tab} />}
      </Box>
    </Stack>
  );
}
