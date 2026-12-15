import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import { Check, Copy } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { IssuedLink } from '../types/link';

interface Props {
  titleId: string;
  title: string;
  issued: IssuedLink;
  onClose: () => void;
}

/** The body of a dialog that shows a new Invitation or Reset Link, which cannot be asked for again. */
export function IssuedLinkView({ titleId, title, issued, onClose }: Props) {
  const { t, i18n } = useTranslation();
  const [copied, setCopied] = useState(false);
  const expiresAt = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'medium', timeStyle: 'short' }).format(
    new Date(issued.expiresAt),
  );
  // Browsers offer the clipboard only over HTTPS and on localhost: elsewhere the text is selected by hand.
  const canCopy = 'clipboard' in navigator;

  return (
    <>
      <DialogTitle id={titleId}>{title}</DialogTitle>
      <DialogContent>
        <Stack spacing={2} sx={{ pt: 1 }}>
          <Alert severity={issued.emailSent ? 'success' : 'info'}>
            {t(issued.emailSent ? 'common:link.emailed' : 'common:link.notEmailed')}
          </Alert>
          <TextField
            label={t('common:link.label')}
            value={issued.link}
            helperText={t('common:link.hint', { expiresAt })}
            onFocus={(event) => event.target.select()}
            slotProps={{ htmlInput: { readOnly: true } }}
          />
        </Stack>
      </DialogContent>
      <DialogActions>
        {canCopy && (
          <Button
            startIcon={copied ? <Check /> : <Copy />}
            onClick={() =>
              // A refusal leaves the label unchanged, and the link can still be selected.
              void navigator.clipboard.writeText(issued.link).then(
                () => setCopied(true),
                () => setCopied(false),
              )
            }
          >
            {t(copied ? 'common:link.copied' : 'common:link.copy')}
          </Button>
        )}
        <Button variant="contained" color="accent" onClick={onClose}>
          {t('common:users.close')}
        </Button>
      </DialogActions>
    </>
  );
}
