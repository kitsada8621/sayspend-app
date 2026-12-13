import Box from '@mui/material/Box';
import Card from '@mui/material/Card';
import CardActions from '@mui/material/CardActions';
import CardContent from '@mui/material/CardContent';
import Chip from '@mui/material/Chip';
import Typography from '@mui/material/Typography';
import { Check, ClipboardCheck, X } from 'lucide-react';
import { useId, type ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { Proposal } from '../types/chat';

interface Props {
  title: string;
  status: Proposal['status'];
  // A red card, for what is to be deleted.
  danger?: boolean;
  children: ReactNode;
  // The buttons of a card that can still be decided.
  actions: ReactNode;
  // Dialogs that the card opens.
  dialogs?: ReactNode;
}

const ICONS = { pending: ClipboardCheck, confirmed: Check, cancelled: X };

// The mockup's card: a title, the status of the decision, the content and its buttons.
export function ProposalFrame({ title, status, danger = false, children, actions, dialogs }: Props) {
  const { t } = useTranslation();
  const titleId = useId();
  const Icon = ICONS[status];

  return (
    <Card
      role="group"
      aria-labelledby={titleId}
      sx={[
        { mt: 1.5, maxWidth: (theme) => theme.spacing(58.75), overflowWrap: 'anywhere', borderRadius: '18px' },
        danger &&
          ((theme) => ({
            backgroundColor: `color-mix(in srgb, ${theme.vars!.palette.error.main} 9%, ${theme.vars!.palette.background.paper})`,
          })),
      ]}
    >
      <CardContent sx={{ px: 2.125, pt: 1.875, pb: 0 }}>
        <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 1.25, mb: 1.25 }}>
          <Typography
            id={titleId}
            component="h2"
            sx={{ fontSize: 12, fontWeight: 700, color: danger ? 'error.main' : 'text.primary' }}
          >
            {title}
          </Typography>
          <Chip
            size="small"
            color="secondary"
            icon={<Icon size={11} aria-hidden />}
            label={t(`common:proposal.status.${danger && status === 'confirmed' ? 'deleted' : status}`)}
            sx={{ flexShrink: 0, fontSize: 9, fontWeight: 600 }}
          />
        </Box>
        {children}
      </CardContent>
      <CardActions
        disableSpacing
        sx={(theme) => ({
          px: 2.125,
          pt: status === 'pending' ? 1.375 : 0,
          pb: 1.875,
          gap: 0.875,
          flexWrap: 'wrap',
          // The mockup's small buttons; a phone keeps the height a finger needs.
          [theme.breakpoints.up('sm')]: { '& .MuiButton-root': { minHeight: 0, padding: '9px 14px', fontSize: 10, fontWeight: 600 } },
        })}
      >
        {status === 'pending' && actions}
      </CardActions>
      {dialogs}
    </Card>
  );
}
