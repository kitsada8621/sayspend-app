import Box from '@mui/material/Box';
import CircularProgress from '@mui/material/CircularProgress';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import type { ChatMessage, ChatStatus, Proposal } from '../types/chat';
import { Markdown } from './Markdown';
import { ProposalCard } from './ProposalCard';

interface Props {
  messages: ChatMessage[];
  // The reply being written, if any.
  reply?: { status: ChatStatus; text: string; proposals: Proposal[] };
}

// The User's own messages sit on the right, the agent's on the left.
export function ChatMessages({ messages, reply }: Props) {
  const { t } = useTranslation();
  const end = useRef<HTMLDivElement>(null);
  const lastId = messages.at(-1)?.id;

  // Follows the conversation as it grows, but not when earlier messages are added above.
  useEffect(() => {
    end.current?.scrollIntoView?.({ block: 'nearest' });
  }, [lastId, reply?.text, reply?.proposals.length]);

  return (
    <Stack spacing={2}>
      {messages.map((message) =>
        message.role === 'user' ? (
          <Box
            key={message.id}
            sx={{
              alignSelf: 'flex-end',
              maxWidth: '85%',
              px: 2,
              py: 1,
              borderRadius: (theme) => `${theme.radii.lg}px`,
              bgcolor: 'secondary.main',
              color: 'secondary.contrastText',
            }}
          >
            <Typography sx={{ whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' }}>{message.content}</Typography>
          </Box>
        ) : (
          <Box key={message.id} sx={{ minWidth: 0 }}>
            <Markdown text={message.content} />
            {message.proposals?.map((proposal) => <ProposalCard key={proposal.id} proposal={proposal} />)}
          </Box>
        ),
      )}
      {reply && (
        <Box sx={{ minWidth: 0 }}>
          <Markdown text={reply.text} />
          {/* A card can be decided once its reply is finished. */}
          {reply.proposals.map((proposal) => <ProposalCard key={proposal.id} proposal={proposal} waiting />)}
          <Stack direction="row" spacing={1} role="status" sx={{ alignItems: 'center', color: 'text.secondary' }}>
            <CircularProgress size={16} aria-hidden />
            <Typography variant="body2">{t(`common:chat.status.${reply.status}`)}</Typography>
          </Stack>
        </Box>
      )}
      <div ref={end} />
    </Stack>
  );
}
