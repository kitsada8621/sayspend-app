import Button from '@mui/material/Button';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import { useTranslation } from 'react-i18next';

interface Props {
  titleId: string;
  title: string;
  password: string;
  onClose: () => void;
}

/** The body of a dialog that shows a Temporary Password, which cannot be asked for again. */
export function TemporaryPassword({ titleId, title, password, onClose }: Props) {
  const { t } = useTranslation();

  return (
    <>
      <DialogTitle id={titleId}>{title}</DialogTitle>
      <DialogContent>
        <Stack sx={{ pt: 1 }}>
          <TextField
            label={t('common:users.temporaryPassword')}
            value={password}
            helperText={t('common:users.temporaryPasswordHint')}
            onFocus={(event) => event.target.select()}
            slotProps={{ htmlInput: { readOnly: true } }}
          />
        </Stack>
      </DialogContent>
      <DialogActions>
        <Button variant="contained" color="accent" onClick={onClose}>
          {t('common:users.close')}
        </Button>
      </DialogActions>
    </>
  );
}
