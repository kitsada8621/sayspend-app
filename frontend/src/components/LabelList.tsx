import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import IconButton from '@mui/material/IconButton';
import LinearProgress from '@mui/material/LinearProgress';
import List from '@mui/material/List';
import ListItem from '@mui/material/ListItem';
import ListItemText from '@mui/material/ListItemText';
import Stack from '@mui/material/Stack';
import { Pencil, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useLabels } from '../hooks/useLabels';
import type { Label, LabelKind } from '../types/label';
import { DeleteLabelDialog } from './DeleteLabelDialog';
import { EmptyCard } from './EmptyCard';
import { LabelFormDialog } from './LabelFormDialog';
import { Pager } from './Pager';

const PAGE_SIZE = 20;

export function LabelList({ kind }: { kind: LabelKind }) {
  const { t } = useTranslation();
  // Counted from 0, as MUI does.
  const [page, setPage] = useState(0);
  const list = useLabels(kind, page + 1, PAGE_SIZE);
  const [editing, setEditing] = useState(false);
  const [deleting, setDeleting] = useState(false);
  // Null while adding a new one.
  const [target, setTarget] = useState<Label | null>(null);

  // The last item of the last page was deleted.
  if (page > 0 && !list.isPlaceholderData && list.data?.labels.length === 0) setPage(page - 1);

  return (
    <Stack spacing={2} sx={{ alignItems: 'flex-start' }}>
      <Button
        sx={{ alignSelf: 'flex-end' }}
        variant="contained"
        color="accent"
        startIcon={<Plus />}
        onClick={() => {
          setTarget(null);
          setEditing(true);
        }}
      >
        {t(`common:labels.${kind}.add`)}
      </Button>
      {list.error && <Alert severity="error">{list.error.message}</Alert>}
      {list.isPending && <LinearProgress aria-label={t('common:loading')} sx={{ alignSelf: 'stretch' }} />}
      {list.data?.totalItems === 0 && <EmptyCard message={t(`common:labels.${kind}.empty`)} />}
      {!!list.data?.totalItems && (
        <Card sx={{ alignSelf: 'stretch' }}>
          <List disablePadding>
            {list.data.labels.map((label) => (
              <ListItem
                key={label.id}
                secondaryAction={
                  <>
                    <IconButton
                      aria-label={t('common:labels.rename', { name: label.name })}
                      onClick={() => {
                        setTarget(label);
                        setEditing(true);
                      }}
                    >
                      <Pencil />
                    </IconButton>
                    <IconButton
                      color="error"
                      aria-label={t('common:labels.delete', { name: label.name })}
                      onClick={() => {
                        setTarget(label);
                        setDeleting(true);
                      }}
                    >
                      <Trash2 />
                    </IconButton>
                  </>
                }
                // Keeps a long name clear of the two buttons.
                sx={{ pr: 14, pl: 2, '& + li': { borderTop: 1, borderColor: 'divider' } }}
              >
                <ListItemText primary={label.name} sx={{ overflowWrap: 'anywhere' }} />
              </ListItem>
            ))}
          </List>
        </Card>
      )}
      {!!list.data && list.data.totalItems > PAGE_SIZE && (
        <Pager page={page} pageSize={PAGE_SIZE} totalItems={list.data.totalItems} onChange={setPage} sx={{ alignSelf: 'stretch' }} />
      )}
      <LabelFormDialog open={editing} kind={kind} label={target} onClose={() => setEditing(false)} />
      <DeleteLabelDialog open={deleting} kind={kind} label={target} onClose={() => setDeleting(false)} />
    </Stack>
  );
}
