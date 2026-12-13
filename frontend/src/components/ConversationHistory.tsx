import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import IconButton from '@mui/material/IconButton';
import List from '@mui/material/List';
import ListItem from '@mui/material/ListItem';
import ListItemButton from '@mui/material/ListItemButton';
import ListItemText from '@mui/material/ListItemText';
import Menu from '@mui/material/Menu';
import MenuItem from '@mui/material/MenuItem';
import Typography from '@mui/material/Typography';
import { Ellipsis } from 'lucide-react';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { NavLink, useLocation, useNavigate } from 'react-router';
import { useConversations } from '../hooks/useChat';
import type { Conversation } from '../types/chat';
import { AGE_GROUPS, ageGroupOf, type AgeGroup } from '../utils/date';
import { DeleteConversationDialog } from './DeleteConversationDialog';
import { RenameConversationDialog } from './RenameConversationDialog';

const LABEL_SX = { px: 1.25, pb: 0.875, fontSize: 10, fontWeight: 700, letterSpacing: '.45px', color: 'text.secondary' };

export function ConversationHistory({ onNavigate }: { onNavigate: () => void }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const list = useConversations();
  const conversations = list.data?.pages.flatMap((page) => page.conversations) ?? [];
  const [menu, setMenu] = useState<{ anchor: HTMLElement; conversation: Conversation } | null>(null);
  const [dialog, setDialog] = useState<'rename' | 'delete' | null>(null);
  // Every opening of a dialog gets a new number, which is its key.
  const [opening, setOpening] = useState(0);
  // Kept after closing, for the closing animation.
  const [target, setTarget] = useState<Conversation | null>(null);
  const groupId = useId();

  const titleOf = (conversation: Conversation) => conversation.title ?? t('common:chat.newChat');

  const groups = new Map<AgeGroup, Conversation[]>(AGE_GROUPS.map((group) => [group, []]));
  const now = new Date();
  for (const conversation of conversations) groups.get(ageGroupOf(conversation.updatedAt, now))?.push(conversation);

  function choose(action: 'rename' | 'delete') {
    setTarget(menu?.conversation ?? null);
    setOpening((current) => current + 1);
    setDialog(action);
    setMenu(null);
  }

  // An empty history needs no landmark of its own. The dialogs stay, to finish what they do.
  const empty = conversations.length === 0 && !list.error;

  return (
    <Box
      component={empty ? 'div' : 'nav'}
      aria-label={empty ? undefined : t('common:chat.history')}
      // Takes the room that is left, so that the menu stays at the bottom.
      sx={{ display: 'flex', flexDirection: 'column', flexGrow: 1, minHeight: (theme) => theme.spacing(12), mt: 2 }}
    >
      {!empty && (
        <Typography component="p" sx={LABEL_SX}>
          {t('common:chat.history')}
        </Typography>
      )}
      <Box sx={{ overflowY: 'auto', minHeight: 0, scrollbarWidth: 'thin' }}>
        {list.error && <Alert severity="error">{list.error.message}</Alert>}
        {AGE_GROUPS.map((group) => {
          const members = groups.get(group) ?? [];
          if (members.length === 0) return null;
          const labelId = `${groupId}-${group}`;
          return (
            <Box key={group} sx={{ mb: 1.625 }}>
              <Typography id={labelId} component="h2" sx={LABEL_SX}>
                {t(`common:chat.group.${group}`)}
              </Typography>
              <List disablePadding aria-labelledby={labelId}>
                {members.map((conversation) => (
                  <ListItem
                    key={conversation.id}
                    disablePadding
                    // With a mouse the menu button shows on hover and focus. A touch screen has neither.
                    sx={{
                      '@media (hover: hover)': {
                        '& .MuiListItemSecondaryAction-root': { opacity: 0 },
                        '&:hover .MuiListItemSecondaryAction-root, &:focus-within .MuiListItemSecondaryAction-root': {
                          opacity: 1,
                        },
                        '& .MuiListItemSecondaryAction-root:has([aria-expanded="true"])': { opacity: 1 },
                      },
                    }}
                    secondaryAction={
                      <IconButton
                        edge="end"
                        aria-label={t('common:chat.options', { title: titleOf(conversation) })}
                        aria-haspopup="menu"
                        aria-expanded={menu?.conversation.id === conversation.id}
                        onClick={(event) => setMenu({ anchor: event.currentTarget, conversation })}
                      >
                        <Ellipsis />
                      </IconButton>
                    }
                  >
                    <ListItemButton
                      component={NavLink}
                      to={`/chat/${conversation.id}`}
                      onClick={onNavigate}
                      sx={{ '&[aria-current="page"]': { fontWeight: 600 } }}
                    >
                      <ListItemText
                        primary={titleOf(conversation)}
                        slotProps={{ primary: { noWrap: true, sx: { fontSize: 12, fontWeight: 'inherit' } } }}
                      />
                    </ListItemButton>
                  </ListItem>
                ))}
              </List>
            </Box>
          );
        })}
        {list.hasNextPage && (
          <Button fullWidth loading={list.isFetchingNextPage} onClick={() => void list.fetchNextPage()}>
            {t('common:chat.more')}
          </Button>
        )}
      </Box>
      <Menu anchorEl={menu?.anchor ?? null} open={menu !== null} onClose={() => setMenu(null)}>
        <MenuItem onClick={() => choose('rename')}>{t('common:chat.rename')}</MenuItem>
        <MenuItem onClick={() => choose('delete')}>{t('common:chat.delete')}</MenuItem>
      </Menu>
      <RenameConversationDialog key={opening} open={dialog === 'rename'} conversation={target} onClose={() => setDialog(null)} />
      <DeleteConversationDialog
        open={dialog === 'delete'}
        conversation={target}
        onClose={() => setDialog(null)}
        onDeleted={(id) => pathname === `/chat/${id}` && void navigate('/')}
      />
    </Box>
  );
}
