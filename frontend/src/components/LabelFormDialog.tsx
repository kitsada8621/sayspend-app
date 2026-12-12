import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import TextField from '@mui/material/TextField';
import { useId, useState, type SyntheticEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { useSaveLabel } from '../hooks/useLabels';
import type { Label, LabelKind } from '../types/label';
import { labelNameError } from '../utils/labelForm';

interface Props {
  open: boolean;
  kind: LabelKind;
  // The one being renamed, or null to add one. Kept after closing, for the closing animation.
  label: Label | null;
  onClose: () => void;
}

export function LabelFormDialog({ open, kind, label, onClose }: Props) {
  const { t } = useTranslation();
  const titleId = useId();
  const save = useSaveLabel(kind);
  // Null until the User types, so that the field starts with the current name.
  const [typed, setTyped] = useState<string | null>(null);
  const [submitted, setSubmitted] = useState(false);
  const name = typed ?? label?.name ?? '';
  const problem = submitted ? labelNameError(name) : null;
  const fieldError = problem ? t(problem) : save.fieldErrors.get('name');

  function submit(event: SyntheticEvent) {
    event.preventDefault();
    setSubmitted(true);
    if (!labelNameError(name)) save.mutate({ id: label?.id, name }, { onSuccess: onClose });
  }

  function reset() {
    setTyped(null);
    setSubmitted(false);
    save.reset();
  }

  return (
    <Dialog
      open={open}
      onClose={() => !save.isPending && onClose()}
      aria-labelledby={titleId}
      fullWidth
      maxWidth="xs"
      slotProps={{ transition: { onExited: reset } }}
    >
      <form noValidate onSubmit={submit}>
        <DialogTitle id={titleId}>{t(label ? `common:labels.${kind}.renameTitle` : `common:labels.${kind}.add`)}</DialogTitle>
        <DialogContent>
          {save.error && save.fieldErrors.size === 0 && (
            <Alert severity="error" sx={{ mb: 2 }}>
              {save.error.message}
            </Alert>
          )}
          <TextField
            autoFocus
            fullWidth
            margin="dense"
            label={t('common:labels.name')}
            value={name}
            onChange={(event) => setTyped(event.target.value)}
            error={!!fieldError}
            helperText={fieldError}
          />
        </DialogContent>
        <DialogActions>
          <Button color="inherit" disabled={save.isPending} onClick={onClose}>
            {t('common:labels.cancel')}
          </Button>
          <Button type="submit" variant="contained" color="accent" loading={save.isPending}>
            {t('common:labels.save')}
          </Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}
