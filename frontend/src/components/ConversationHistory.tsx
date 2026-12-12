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
import { Ellipsis } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { NavLink, useLocation, useNavigate } from 'react-router';
import { useConversations } from '../hooks/useChat';
import type { Conversation } from '../types/chat';
import { formatTimestampDay } from '../utils/format';
import { DeleteConversationDialog } from './DeleteConversationDialog';
import { RenameConversationDialog } from './RenameConversationDialog';

export function ConversationHistory({ onNavigate }: { onNavigate: () => void }) {
  const { t, i18n } = useTranslation();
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

  const titleOf = (conversation: Conversation) => conversation.title ?? t('common:chat.newChat');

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
      sx={{ overflowY: 'auto', minHeight: 0 }}
    >
      {list.error && (
        <Alert severity="error" sx={{ mx: 1 }}>
          {list.error.message}
        </Alert>
      )}
      <List dense disablePadding={empty}>
        {conversations.map((conversation) => (
          <ListItem
            key={conversation.id}
            disablePadding
            secondaryAction={
              <IconButton
                edge="end"
                aria-label={t('common:chat.options', { title: titleOf(conversation) })}
                aria-haspopup="menu"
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
              sx={{ '&[aria-current="page"]': { bgcolor: 'secondary.main', color: 'secondary.contrastText' } }}
            >
              <ListItemText
                primary={titleOf(conversation)}
                secondary={formatTimestampDay(conversation.updatedAt, i18n.language)}
                slotProps={{ primary: { noWrap: true } }}
              />
            </ListItemButton>
          </ListItem>
        ))}
      </List>
      {list.hasNextPage && (
        <Button fullWidth loading={list.isFetchingNextPage} onClick={() => void list.fetchNextPage()}>
          {t('common:chat.more')}
        </Button>
      )}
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
