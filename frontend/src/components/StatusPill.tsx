import Chip from '@mui/material/Chip';
import type { LucideIcon } from 'lucide-react';

interface Props {
  label: string;
  icon: LucideIcon;
  // Set for a status that still waits for something, or is switched off.
  muted?: boolean;
  fontSize?: number;
}

/** The mockup's status pill. */
export function StatusPill({ label, icon: Icon, muted = false, fontSize }: Props) {
  return (
    <Chip
      data-testid="status-pill"
      size="small"
      color="secondary"
      icon={<Icon size={11} aria-hidden />}
      label={label}
      sx={[{ flexShrink: 0, fontWeight: 600, fontSize }, muted && { bgcolor: 'background.raised', color: 'text.secondary' }]}
    />
  );
}
