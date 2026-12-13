import Avatar from '@mui/material/Avatar';
import Box from '@mui/material/Box';
import CircularProgress from '@mui/material/CircularProgress';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import { Bot } from 'lucide-react';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { useSession } from '../hooks/useSession';
import type { ChatMessage, ChatStatus, Proposal } from '../types/chat';
import { formatTime } from '../utils/format';
import { Markdown } from './Markdown';
import { ProposalCard } from './ProposalCard';
import { UserAvatar } from './UserAvatar';

interface Props {
  messages: ChatMessage[];
  // The reply being written, if any.
  reply?: { status: ChatStatus; text: string; proposals: Proposal[] };
}

// The mockup's sizes of a message's text.
const TEXT_SX = { fontSize: { xs: 12, sm: 13 }, lineHeight: 1.85 };

const AVATAR_SIZE = { xs: 28, sm: 31 };

interface MessageProps {
  role: ChatMessage['role'];
  // Missing while the reply is still being written.
  sentAt?: string;
  children: ReactNode;
}

// The User's own messages sit on the right, the agent's on the left.
function Message({ role, sentAt, children }: MessageProps) {
  const { t, i18n } = useTranslation();
  const session = useSession();
  const own = role === 'user';

  return (
    <Box
      component="article"
      sx={{
        display: 'flex',
        flexDirection: own ? 'row-reverse' : 'row',
        alignItems: 'flex-start',
        gap: { xs: 1, sm: 1.5 },
        width: '100%',
        maxWidth: 760,
        mx: 'auto',
      }}
    >
      {own ? (
        <UserAvatar email={session.status === 'authenticated' ? session.user.email : ''} size={AVATAR_SIZE} />
      ) : (
        <Avatar aria-hidden sx={{ width: AVATAR_SIZE, height: AVATAR_SIZE, bgcolor: 'background.primarySoft', color: 'primary.main' }}>
          <Bot size={16} />
        </Avatar>
      )}
      <Box
        sx={{
          display: 'flex',
          flexDirection: 'column',
          alignItems: own ? 'flex-end' : 'stretch',
          minWidth: 0,
          pt: 0.25,
          // The agent takes the whole width, so that a table has room.
          ...(own ? { maxWidth: { xs: '84%', sm: 'min(75%, 560px)' } } : { flexGrow: 1 }),
        }}
      >
        <Typography sx={{ fontSize: 10, fontWeight: 600, color: 'text.secondary', mb: 0.75, mx: 0.25 }}>
          {t(`common:chat.sender.${role}`)}
        </Typography>
        {children}
        {sentAt && (
          <Typography
            component="time"
            dateTime={sentAt}
            sx={{ display: 'block', fontSize: 9, color: 'text.secondary', mt: 0.75, mx: 0.375 }}
          >
            {formatTime(sentAt, i18n.language)}
          </Typography>
        )}
      </Box>
    </Box>
  );
}

interface AgentTextProps {
  text: string;
  proposals?: Proposal[];
  // True while the reply that made the cards is still being written.
  waiting?: boolean;
}

function AgentText({ text, proposals, waiting }: AgentTextProps) {
  return (
    <>
      <Box sx={TEXT_SX}>
        <Markdown text={text} />
      </Box>
      {/* A card can be decided once its reply is finished. */}
      {proposals?.map((proposal) => <ProposalCard key={proposal.id} proposal={proposal} waiting={waiting} />)}
    </>
  );
}

export function ChatMessages({ messages, reply }: Props) {
  const { t } = useTranslation();
  return (
    <Stack sx={{ gap: { xs: '21px', sm: 3 } }}>
      {messages.map((message) => (
        <Message key={message.id} role={message.role} sentAt={message.createdAt}>
          {message.role === 'user' ? (
            <Typography
              sx={{
                ...TEXT_SX,
                px: 2,
                py: 1.5,
                borderRadius: '20px 7px 20px 20px',
                bgcolor: 'secondary.main',
                color: 'secondary.contrastText',
                whiteSpace: 'pre-wrap',
                overflowWrap: 'anywhere',
              }}
            >
              {message.content}
            </Typography>
          ) : (
            <Box sx={{ px: 0.25 }}>
              <AgentText text={message.content} proposals={message.proposals} />
            </Box>
          )}
        </Message>
      ))}
      {reply && (
        <Message role="assistant">
          <Box sx={{ px: 0.25 }}>
            <AgentText text={reply.text} proposals={reply.proposals} waiting />
            <Stack direction="row" spacing={1} role="status" sx={{ alignItems: 'center', color: 'text.secondary' }}>
              <CircularProgress size={16} aria-hidden />
              <Typography variant="body2">{t(`common:chat.status.${reply.status}`)}</Typography>
            </Stack>
          </Box>
        </Message>
      )}
    </Stack>
  );
}
