import Box from '@mui/material/Box';
import Stack from '@mui/material/Stack';
import Tab from '@mui/material/Tab';
import Tabs from '@mui/material/Tabs';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { LabelList } from '../components/LabelList';
import { RecurringList } from '../components/RecurringList';
import type { LabelKind } from '../types/label';
import type { RecurringKind } from '../types/recurring';

const TABS = ['fixedCost', 'income', 'category', 'paymentMethod'] as const;
type ManageTab = RecurringKind | LabelKind;

const isRecurring = (tab: ManageTab): tab is RecurringKind => tab === 'income' || tab === 'fixedCost';

export function ManagePage() {
  const { t } = useTranslation();
  const [tab, setTab] = useState<ManageTab>('fixedCost');
  const id = useId();

  return (
    <Stack spacing={2}>
      <Tabs
        value={tab}
        onChange={(_, next: ManageTab) => setTab(next)}
        variant="scrollable"
        allowScrollButtonsMobile
        // The mockup's pills in place of MUI's underline.
        sx={(theme) => ({
          '& .MuiTabs-indicator': { display: 'none' },
          '& .MuiTabs-list': { gap: 1 },
          '& .MuiTab-root': { borderRadius: `${theme.radii.sm}px`, color: 'text.secondary' },
          '& .MuiTab-root.Mui-selected': { bgcolor: 'secondary.main', color: 'secondary.contrastText' },
          [theme.breakpoints.up('sm')]: {
            minHeight: 0,
            '& .MuiTab-root': { minHeight: theme.spacing(4.75), paddingTop: 0.5, paddingBottom: 0.5 },
          },
        })}
      >
        {TABS.map((value) => (
          <Tab
            key={value}
            value={value}
            id={`${id}-${value}`}
            aria-controls={`${id}-panel`}
            label={t(isRecurring(value) ? `common:${value}.tab` : `common:labels.${value}.tab`)}
          />
        ))}
      </Tabs>
      <Box role="tabpanel" id={`${id}-panel`} aria-labelledby={`${id}-${tab}`}>
        {/* The key starts each tab on its first page. */}
        {isRecurring(tab) ? <RecurringList key={tab} kind={tab} /> : <LabelList key={tab} kind={tab} />}
      </Box>
    </Stack>
  );
}
